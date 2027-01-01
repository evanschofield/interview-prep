---
id: lesson-090
slug: processes-and-threads
title: Processes and threads
section: core-cs
order: 1
summary: What a process isolates, what its threads share, and how to choose between them for waiting and computing work.
minutes: 10
has_code: true
related_lessons: [concurrency, memory, networking]
related_problems: []
rapid_fire_topics: [operating-systems, concurrency]
self_check:
  - question: One thread of a process appends to a list. Which other threads and processes see the new item?
    answer: Every thread of that process can reach the same list, because they share one address space. Another process can't, unless the two set up shared memory or send the data across. Seeing it reliably also needs synchronization between the threads.
  - question: Why does switching between two processes usually cost more than switching between two threads of one process?
    answer: Both switches save and restore registers. A switch to another process also changes the address space, so cached address translations and often cached data help much less.
  - question: A server handles requests that mostly wait for a database. Name two ways to hold thousands of waiting requests without thousands of operating system threads.
    answer: Use asynchronous input and output with an event loop, or lightweight threads that the language runtime schedules, such as Java virtual threads. Both let one operating system thread serve many tasks that are waiting.
  - question: A child process has finished, but it still appears in the process list. Why?
    answer: It is a zombie. The kernel keeps its process ID and exit status until the parent collects them with a wait call. If the parent exits first, another process adopts the child and collects it.
---

A **process** is a running program with its own memory and resources. A **thread** is one sequence of execution inside a process, and every process has at least one.

Interviewers ask about the difference because it decides what a crash destroys, how parts of a program communicate and whether adding cores helps.

## Intuition

A translation bureau gives each client a locked room. The room holds that client's documents, glossary and open reference books. Each translator in the room keeps a private notepad and a finger on their current line.

The room is a process. Each translator is a thread.

- Translators in one room share the glossary. A new entry is there for all of them, and so is a wrong one.
- Someone in another room can't read it. You have to send a copy through the door.
- If the room catches fire, everyone in it stops, and the other rooms carry on.

## How it works

### What is shared

The list below is for Linux and other POSIX systems.

| Shared by the threads of a process | Each thread's own |
|---|---|
| Code, global variables and the heap | Stack (local variables and return addresses) |
| Open files and sockets | Registers, including the instruction pointer |
| Process ID, user ID and current directory | Thread ID and `errno` |

A thread's stack is its own, but not protected: another thread of the process can reach it through a pointer or reference, as the C++ program below does.

A process sees **virtual addresses**, which the operating system maps to physical memory separately for each process. That mapping is what keeps one process out of another. The [memory](/learn/memory) lesson explains it.

On Linux, the kernel creates both with the same mechanism, `clone`. Flags decide whether the new task shares its parent's memory and open files.

### Context switches

A core runs one thread at a time, or with simultaneous multithreading presents two or more logical processors, which share its execution units. The **scheduler** takes a processor away and gives it to another thread, either when the running thread waits for something or when its time is up (**preemption**).

```text
           chosen by the scheduler
   ready  ------------------------>  running  ----->  finished
     ^    <------------------------     |
     |          time is up              | waits for disk, network or a lock
     |                                  v
     +-----------------------------  blocked
             the wait is over
```

A **context switch** saves the registers of one thread and loads those of another. If the next thread belongs to a different process, the address space changes too. Cached address translations and cached data then help less, so the next work starts slower.

### Creating a process

On Unix, `fork` copies the calling process, and `exec` replaces the program in a process. Linux copies memory lazily: parent and child share pages until one of them writes (**copy-on-write**), so `fork` mainly costs the copying of the page tables.

The child of a multithreaded process has only one thread, the one that called `fork`. A lock that another thread held stays locked in the child forever. Until it calls `exec`, the child should use only the few functions that are safe in a signal handler.

When a process ends, the kernel keeps its exit status until the parent collects it with `wait`. Until then it is a **zombie**. An **orphan** is a running child whose parent has exited, and another process adopts it.

### Communication between processes

Processes don't share ordinary variables, so they use **inter-process communication** (IPC):

- **Pipes** carry a stream of bytes, often between a parent and its child.
- **Sockets** also work between machines.
- **Shared memory** maps the same pages into both processes. It avoids copying, and it brings back the need for [synchronization](/learn/concurrency).
- **Signals** notify a process that something happened and carry very little data.

### Failures

By default, a fault such as an invalid memory access ends the whole process, with all its threads. An exception that nobody catches behaves differently by language:

| Language | An uncaught exception in an extra thread |
|---|---|
| Python | Ends that thread and prints the error |
| Java | Ends that thread |
| C++ | Calls `std::terminate`, which ends the process |
| Node worker | Ends the worker and raises an `error` event in the parent, which crashes it if nothing listens |

### Threads in the four languages

- **Java:** a `Thread` is normally a **platform thread** backed by one operating system thread. A **virtual thread** (Java 21 and later) is scheduled by the JVM, which parks it during most blocking calls so that its operating system thread can run others. It adds scale for waiting work, not speed for computing.
- **C++:** `std::thread` and `std::jthread` are operating system threads in the common implementations. The standard library has no processes, so you call the operating system.
- **Python:** threads are operating system threads, but the default CPython build runs Python bytecode in only one of them at a time per interpreter. For parallel computing, use `multiprocessing` or `concurrent.interpreters`. On Linux, Python 3.14 starts `multiprocessing` workers with `forkserver` by default rather than `fork`, and falls back to `spawn` in some cases. Both import your script again and skip its `if __name__ == "__main__":` block, so a global changed there keeps its first value in the workers.
- **TypeScript on Node:** your code runs on one thread. **Workers** are threads with separate JavaScript heaps that exchange copies of messages, and share only a `SharedArrayBuffer`.

## Code

A tally starts at 12 pages. A second thread adds 3 to the same memory. Then a child process gets the number, adds 5 to its own copy and reports back. The parent's value doesn't change.

```python
import subprocess
import sys
import threading

pages = 12


def add_in_thread():
    global pages
    pages += 3


translator = threading.Thread(target=add_in_thread)
translator.start()
translator.join()
print(f"after the second thread: {pages} pages")

child = "pages = int(input()); pages += 5; print(pages)"
reply = subprocess.run(
    [sys.executable, "-c", child],
    input=f"{pages}\n",
    capture_output=True,
    text=True,
    check=True,
)
print(f"the child process reached: {reply.stdout.strip()} pages")
print(f"the parent still has: {pages} pages")
```

```java
import java.io.IOException;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;

public class Main {
    static int pages = 12;

    public static void main(String[] args) throws IOException, InterruptedException {
        if (args.length == 1) { // This is the child process.
            System.out.print(Integer.parseInt(args[0]) + 5);
            return;
        }
        Thread translator = new Thread(() -> pages += 3);
        translator.start();
        translator.join();
        System.out.println("after the second thread: " + pages + " pages");

        Process child = new ProcessBuilder(
                System.getProperty("java.home") + "/bin/java",
                "-Xmx32m", "-XX:+UseSerialGC", "-XX:TieredStopAtLevel=1", "-XX:-UsePerfData",
                "-cp", System.getProperty("java.class.path"),
                "Main", Integer.toString(pages))
                .redirectError(ProcessBuilder.Redirect.INHERIT)
                .start();
        String reply = new String(child.getInputStream().readAllBytes(), StandardCharsets.UTF_8);
        if (child.waitFor() != 0) throw new IllegalStateException("child failed");
        System.out.println("the child process reached: " + reply + " pages");
        System.out.println("the parent still has: " + pages + " pages");
    }
}
```

```cpp
#include <sys/wait.h>
#include <unistd.h>

#include <iostream>
#include <thread>

int main() {
    int pages = 12;
    {
        std::jthread translator([&] { pages += 3; });
    }  // The thread joins here.
    std::cout << "after the second thread: " << pages << " pages\n";

    int channel[2];
    if (pipe(channel) != 0) return 1;
    std::cout.flush();  // A child that flushed would otherwise print it again.
    pid_t child = fork();
    if (child < 0) return 1;
    if (child == 0) {
        pages += 5;  // Changes only the child's copy.
        ssize_t sent = write(channel[1], &pages, sizeof pages);
        _exit(sent == sizeof pages ? 0 : 1);
    }
    close(channel[1]);
    int reply = 0;
    ssize_t received = read(channel[0], &reply, sizeof reply);
    close(channel[0]);
    int status = 0;
    if (waitpid(child, &status, 0) != child) return 1;
    if (received != sizeof reply || !WIFEXITED(status) || WEXITSTATUS(status) != 0) return 1;
    std::cout << "the child process reached: " << reply << " pages\n";
    std::cout << "the parent still has: " << pages << " pages\n";
}
```

```typescript
import { spawnSync } from "node:child_process";
import { Worker } from "node:worker_threads";

const tally = new Int32Array(new SharedArrayBuffer(4));
tally[0] = 12;

const translator = new Worker(
  `const { workerData } = require("node:worker_threads");
   Atomics.add(workerData, 0, 3);`,
  { eval: true, workerData: tally },
);
await new Promise<void>((resolve, reject) => {
  translator.on("error", reject);
  translator.on("exit", () => resolve());
});
console.log(`after the second thread: ${tally[0]} pages`);

const child = `console.log(Number(require("node:fs").readFileSync(0, "utf8")) + 5);`;
const reply = spawnSync(process.execPath, ["-e", child], {
  input: `${tally[0]}`,
  encoding: "utf8",
});
if (reply.status !== 0) throw new Error("child failed");
console.log(`the child process reached: ${reply.stdout.trim()} pages`);
console.log(`the parent still has: ${tally[0]} pages`);
```

All four print:

```text
after the second thread: 15 pages
the child process reached: 20 pages
the parent still has: 15 pages
```

Only C++ uses `fork`, so only its child starts with a copy of the parent's memory, and it returns the result through a pipe. The others start a new program. Python and TypeScript send it the number through a pipe, and Java passes it as a command-line argument.

## Cost

| Step | What it costs |
|---|---|
| Create a thread | A stack and a kernel task |
| Fork a process | Copying page tables, which grow with the mapped memory, then one page copy for each shared page written |
| Start a new program | Loading it, plus starting the runtime for Java, Python or Node |
| Switch threads | Saving and restoring registers, plus colder caches |
| Switch processes | The same, plus a change of address space |

Threads and processes don't speed up computing beyond the number of free cores. With t threads that compute on c cores, at most the smaller of t and c run at once. Waiting work is different: a thread that is blocked uses no core, only memory.

To size a fixed **thread pool**, start from cores x (1 + wait / compute). A task that computes for 5 ms and waits for 45 ms keeps its thread off the core 90% of the time, so 4 cores can serve 4 x (1 + 45 / 5) = 40 threads. Treat that as a first guess. It assumes similar tasks, nothing else on the cores and waits that don't grow with load. A database that allows 10 connections makes 40 threads pointless, and each thread costs memory. Measure.

## Common mistakes

- **Expecting a child's change in the parent.** It changed a copy. Send the result back.
- **Forking a multithreaded program** and then using locks or buffered output in the child.
- **Never waiting for children**, so zombies pile up until no new process can start.
- **Creating a thread per request without a limit.** Use a bounded pool, asynchronous code or virtual threads.
- **Saying that processes are safe from each other in every way.** They still share files, databases and the machine's memory and cores.

## When to use it

Choose **threads** when tasks work on the same data and you can synchronize access, and copying it would cost too much.

Choose **processes** when a fault or a compromise in one task must not take down the others, when tasks need different permissions or resource limits, or in CPython when computing must run in parallel.

Choose an **event loop or lightweight threads** when very many tasks mostly wait.
