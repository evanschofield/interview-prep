---
id: lesson-091
slug: concurrency
title: Concurrency
section: core-cs
order: 2
summary: Coordinate tasks that share data, and know what Python, Java, C++ and JavaScript promise when they overlap.
minutes: 22
has_code: true
related_lessons: [consistency-and-cap, hash-tables]
related_problems: []
rapid_fire_topics: [concurrency]
self_check:
  - question: Two threads each run count = count + 1 once on a shared count that starts at 0. Why can the result be 1?
    answer: The statement reads, adds and writes in separate steps. Both threads can read 0 before either writes, so both write 1 and one update is lost.
  - question: A C++ program loads and stores a std::atomic counter separately and loses updates. Does it have a data race?
    answer: No. Each access is atomic, so there is no undefined behavior. It has a race condition, because the result depends on timing. It needs one atomic read-modify-write, such as fetch_add, or a lock around both steps.
  - question: A JavaScript program has one thread. How can two async functions still lose an update?
    answer: Each runs without interruption only up to its next await. If one reads a value, awaits, and then writes, the other can change the value in between.
  - question: Thread 1 locks A and then B, and thread 2 locks B and then A. What can happen, and how do you prevent it?
    answer: Each can hold one lock and wait forever for the other, which is a deadlock. Make every thread take the locks in the same order, or take both together with a facility such as std::scoped_lock.
---

**Concurrency** means that several tasks are in progress during the same period. **Parallelism** means that they execute at the same instant, on different processor cores. A single core can run concurrent tasks by switching between them.

Interviewers ask about it because concurrent bugs hide. A program can pass every test and fail in production, so they want to hear you reason about what may happen instead of what usually happens.

## Intuition

Two cashiers share one stock sheet that says 10 jackets. Each sells one. Both look at the sheet and see 10. Both cross it out and write 9. Two jackets left the shop, but the sheet records one sale.

Neither cashier did anything wrong alone. The fault is that "read, subtract, write" can interleave. If the sheet may only be held by one cashier at a time, the second one reads 9.

## How it works

### Threads and shared memory

A **thread** is one sequence of execution. Threads of a process share memory, which makes communication cheap and mistakes easy. The scheduler can switch threads between almost any two steps, so never assume an order that you didn't enforce.

```text
time   thread 1          thread 2          count
 1     read count (0)                        0
 2                       read count (0)      0
 3     write 0 + 1                           1
 4                       write 0 + 1         1
```

### Two different bugs

- A **race condition** is a result that depends on the timing of tasks. The lost update above is one.
- A **data race** is a narrower, technical term: two threads access the same memory location, at least one writes, and nothing orders the two accesses. Languages define their own exact rules and exceptions for atomic operations.

A program can have a race condition without any data race, for example when each read and write is safe but the pair isn't.

### Three things that synchronization gives you

- **Atomicity.** A group of steps happens as one, with no other thread seeing the middle.
- **Visibility.** One thread's writes become visible to another. Without synchronization there may be no guarantee of this.
- **Ordering.** Compilers and processors reorder operations. Synchronization limits how.

The formal relation behind the last two is **happens-before**. If action X happens before action Y, then Y sees the effects of X. Releasing a lock happens before the next acquisition of it, and everything a thread does happens before another thread returns from joining it.

### Tools

| Tool | Use it for |
|---|---|
| Lock (mutex) | Letting one thread at a time run a **critical section**, the code that touches shared data |
| Atomic operation | One indivisible update of one value, such as an add or a compare-and-swap |
| Condition variable | Sleeping until another thread changes some state |
| Semaphore | Limiting how many threads use a resource at once |
| Barrier | Making a group of threads wait for each other |
| Message queue | Passing data between tasks instead of sharing it |

Wait on a condition variable inside a loop that rechecks the condition. A wait can return without a notification (a **spurious wakeup**), and another thread can change the state first.

### Deadlock

A **deadlock** is a set of tasks that wait for each other forever. It needs all four of these conditions, described by Coffman and others: exclusive resources, holding one while waiting for another, no forced release, and a cycle of waiting. Break any one. The usual way is a fixed order for taking locks.

### What each language promises

**Python.** The standard CPython build has a **global interpreter lock** (GIL), so only one thread executes Python bytecode at a time. Threads still help with blocking input and output, because the lock is released during it, but not with CPU-bound Python code. The GIL doesn't make your operations atomic: `count += 1` is several steps, and a switch can fall between them. CPython also offers a **free-threaded** build without the GIL, introduced in 3.13 and officially supported from 3.14, but not the default. There, threads run Python code in parallel. Built-in containers use internal locks, but Python's documentation recommends explicit locks over relying on them. Use `threading.Lock` in both builds, and processes for CPU-bound work on the standard build.

**Java.** The **Java memory model** defines happens-before. A program with no data races behaves as if the threads' steps were interleaved in one order (**sequential consistency**). A program with a data race still has defined, but often surprising, behavior: a thread may keep seeing an old value. A `volatile` field gives visibility and ordering, but `count++` on it is still not atomic. Use `synchronized`, a `Lock`, or classes such as `AtomicInteger`. Accesses to a `long` or `double` that isn't `volatile` may even be split into two halves.

**C++.** A data race is **undefined behavior**: the standard places no requirement on the program at all, not just on the racing value. `volatile` doesn't help. Protect shared data with `std::mutex` or use `std::atomic`. `std::jthread` joins automatically when it is destroyed, and `std::scoped_lock` takes several mutexes without deadlock.

**JavaScript.** Each thread of JavaScript runs an **event loop**: it takes one job from a queue and runs it to completion before the next. Promise reactions go to the **microtask** queue, which is emptied before the loop handles the next timer or input event. An `async` function therefore runs without interruption until it reaches `await`, and other code can run there. **Workers** run in parallel with separate memory and exchange messages. They can share a `SharedArrayBuffer`, and then you need `Atomics`.

## Code

The first part of each program forces the lost update: both tasks read before either writes. A barrier, or an `await` in TypeScript, makes the bad interleaving happen on every run. In real code it happens rarely and unpredictably. The second part has four tasks add 10,000 each, holding a lock around the read and the write.

```python
import threading

unsafe = 0
both_read = threading.Barrier(2)


def unsafe_increment():
    global unsafe
    seen = unsafe
    both_read.wait()
    unsafe = seen + 1


total = 0
lock = threading.Lock()


def safe_increments():
    global total
    for _ in range(10_000):
        with lock:
            total += 1


def run(task, count):
    threads = [threading.Thread(target=task) for _ in range(count)]
    for thread in threads:
        thread.start()
    for thread in threads:
        thread.join()


run(unsafe_increment, 2)
print(f"without a lock: {unsafe}")
run(safe_increments, 4)
print(f"with a lock: {total}")
```

```java
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.BrokenBarrierException;
import java.util.concurrent.CyclicBarrier;
import java.util.concurrent.atomic.AtomicInteger;

public class Main {
    static int total = 0;
    static final Object lock = new Object();

    static void await(CyclicBarrier barrier) {
        try {
            barrier.await();
        } catch (InterruptedException | BrokenBarrierException e) {
            throw new IllegalStateException(e);
        }
    }

    static void run(Runnable task, int count) throws InterruptedException {
        List<Thread> threads = new ArrayList<>();
        for (int i = 0; i < count; i++) threads.add(new Thread(task));
        for (Thread thread : threads) thread.start();
        for (Thread thread : threads) thread.join();
    }

    public static void main(String[] args) throws InterruptedException {
        AtomicInteger unsafe = new AtomicInteger();
        CyclicBarrier bothRead = new CyclicBarrier(2);
        run(() -> {
            int seen = unsafe.get();
            await(bothRead);
            unsafe.set(seen + 1);
        }, 2);
        System.out.println("without a lock: " + unsafe.get());

        run(() -> {
            for (int i = 0; i < 10_000; i++) {
                synchronized (lock) {
                    total++;
                }
            }
        }, 4);
        System.out.println("with a lock: " + total);
    }
}
```

```cpp
#include <atomic>
#include <barrier>
#include <iostream>
#include <mutex>
#include <thread>
#include <vector>

int main() {
    // Atomic accesses keep this free of data races, yet the update is still lost.
    std::atomic<int> unsafe{0};
    std::barrier both_read(2);
    {
        auto increment = [&] {
            int seen = unsafe.load();
            both_read.arrive_and_wait();
            unsafe.store(seen + 1);
        };
        std::jthread first(increment);
        std::jthread second(increment);
    }  // Both threads join here.
    std::cout << "without a lock: " << unsafe.load() << "\n";

    int total = 0;
    std::mutex mutex;
    {
        std::vector<std::jthread> workers;
        for (int w = 0; w < 4; ++w) {
            workers.emplace_back([&] {
                for (int i = 0; i < 10'000; ++i) {
                    std::scoped_lock guard(mutex);
                    ++total;
                }
            });
        }
    }
    std::cout << "with a lock: " << total << "\n";
}
```

```typescript
class Lock {
  private last: Promise<void> = Promise.resolve();

  // Starts each task after the one before it has finished.
  run(task: () => Promise<void>): Promise<void> {
    const result = this.last.then(task);
    this.last = result.catch(() => {});
    return result;
  }
}

async function main(): Promise<void> {
  let unsafe = 0;
  async function unsafeIncrement(): Promise<void> {
    const seen = unsafe;
    await null; // Other code can run here.
    unsafe = seen + 1;
  }
  await Promise.all([unsafeIncrement(), unsafeIncrement()]);
  console.log(`without a lock: ${unsafe}`);

  let total = 0;
  const lock = new Lock();
  async function safeIncrements(): Promise<void> {
    for (let i = 0; i < 10_000; i++) {
      await lock.run(async () => {
        const seen = total;
        await null;
        total = seen + 1;
      });
    }
  }
  await Promise.all([safeIncrements(), safeIncrements(), safeIncrements(), safeIncrements()]);
  console.log(`with a lock: ${total}`);
}

main();
```

All four print:

```text
without a lock: 1
with a lock: 40000
```

The TypeScript lock coordinates async tasks inside one thread. It does nothing between workers.

## Complexity

The locked part does k increments in each of t tasks, so the total work is O(tk). Every increment holds the same lock, so they run one after another: more cores don't reduce the O(tk) time, and handing the lock between cores can make it slower than one thread. The extra memory is O(t) for the tasks. In the TypeScript version the queue holds at most one waiting step per task, because each task waits before it asks again.

**Amdahl's law** gives the general limit. If a fraction s of a job must run serially, p processors speed it up by at most `1 / (s + (1 - s) / p)`. With s = 0.1, two processors give at most about 1.8 times, and no number of processors gives more than 10.

To scale better, share less. Let each thread sum its own part and combine the results at the end.

## Common mistakes

- **Locking the write but not the read.** A check such as "if stock is above zero, subtract one" must hold the lock for both steps.
- **Using different locks** for the same data. A lock protects only the code that uses it.
- **Holding a lock during slow work** such as a network call, so that everyone waits.
- **Testing to prove safety.** A thousand clean runs don't show that a bad interleaving is impossible.
- **Using sleeps to order threads.** A sleep makes an order likely, not certain. Join, or wait for a signal.
- **Assuming that a thread-safe container makes a sequence of calls safe.** "Check, then insert" needs one atomic operation or a lock.
- **Blocking the event loop.** A long synchronous computation in JavaScript stops every other task on that thread.

## When to use it

Use concurrency when tasks spend time waiting for disks, networks or users, or when you must stay responsive during long work. Use parallelism when CPU-bound work splits into independent parts.

Avoid it when the job is short, when each step depends on the previous one, or when the coordination costs more than the work. When you need it, prefer the simplest form that works: independent tasks with no shared data, then message passing, then locks, and only then hand-written lock-free code.
