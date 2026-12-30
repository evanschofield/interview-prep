---
id: lesson-091
slug: concurrency
title: Concurrency
section: core-cs
order: 2
summary: Coordinate tasks that share data, and know what Python, Java, C++ and JavaScript promise when they overlap.
minutes: 10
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

**Concurrency** means that several tasks are in progress during the same period. **Parallelism** means that they execute at the same instant, on different processor cores. One core can run concurrent tasks by switching between them.

Interviewers ask about it because concurrent bugs hide. A program can pass every test and fail in production, so they want to hear you reason about what may happen instead of what usually happens.

## Intuition

Two cashiers share a stock sheet that says 10 jackets. Each sells one. Both read 10, and both write 9. Two jackets left the shop, but the sheet records one sale. Neither did anything wrong alone: "read, subtract, write" interleaved. If only one cashier can hold the sheet at a time, the second reads 9.

## How it works

A **thread** is one sequence of execution. Threads of a process share memory, which makes communication cheap and mistakes easy. The scheduler can switch between them almost anywhere.

```text
time   thread 1          thread 2          count
 1     read count (0)                        0
 2                       read count (0)      0
 3     write 0 + 1                           1
 4                       write 0 + 1         1
```

### Two different bugs

- A **race condition** is a result that depends on the timing of tasks.
- A **data race** is narrower: two threads access the same memory location, at least one writes, and nothing orders the accesses. Each language adds exact rules, for example for atomic operations.

You can have a race condition without a data race, when each read and write is safe but the pair isn't.

### What synchronization gives you

- **Atomicity:** a group of steps happens as one.
- **Visibility:** one thread's writes reach another.
- **Ordering:** limits on how compilers and processors reorder operations.

The last two are defined by **happens-before**: if X happens before Y, then Y sees the effects of X. Releasing a lock happens before the next acquisition of it, and all of a thread's actions happen before another thread returns from joining it.

### Tools

| Tool | Use it for |
|---|---|
| Lock (mutex) | One thread at a time in a **critical section**, the code that touches shared data |
| Read-write lock | Many readers at once, or one writer |
| Atomic operation | One indivisible update of one value |
| Condition variable | Sleeping until shared state changes |
| Semaphore | Limiting how many threads use a resource |
| Barrier | Making threads wait for each other |

**Compare-and-swap** (CAS) is an atomic operation that writes a new value only if the current one still equals the value you expect. To update without a lock, read, compute, then CAS, and retry if it fails. For a counter, a single atomic add such as `fetch_add` is simpler.

The classic use of a condition variable is a **producer-consumer queue**. Consumers sleep while the queue is empty, producers sleep while a bounded queue is full, and each change notifies the other side. Recheck the condition in a loop: a wait can return without a notification (a **spurious wakeup**), and another thread can get there first. Python and Java provide this queue ready-made, as `queue.Queue` and `BlockingQueue`.

### When tasks stop making progress

- **Deadlock:** tasks wait for each other forever. It needs all of Coffman's four conditions: exclusive resources, holding one while waiting for another, no forced release, and a cycle of waiting. The usual fix breaks the cycle with one order for taking locks.
- **Livelock:** tasks keep reacting to each other, for example by backing off and retrying in step, and none advances. Random delays help.
- **Starvation:** one task rarely or never gets a resource because others keep taking it.

### What each language promises

**Python**

- The standard CPython build has a **global interpreter lock** (GIL), one per interpreter, so one thread at a time runs Python bytecode in an interpreter.
- Blocking input and output releases it. `count += 1` is still several steps.
- For CPU-bound work, use processes, or separate interpreters in one process with `concurrent.interpreters` (3.14). Each has its own GIL.
- The **free-threaded** build, officially supported from 3.14 but not the default, runs threads in parallel without a GIL. Lock shared data in both builds.

**Java**

- The **Java memory model** defines happens-before. Without data races, a program behaves as if all threads' steps ran in one interleaved order.
- With a data race, behavior is still defined but can surprise you: a thread may keep seeing an old value.
- `volatile` gives visibility and ordering, but `count++` on it isn't atomic. Use `synchronized`, a `Lock` or `AtomicInteger`.
- A non-volatile `long` or `double` write may be split in two halves.

**C++**

- A data race is **undefined behavior**: the standard places no requirement on the whole program.
- `volatile` doesn't help. Use `std::mutex` or `std::atomic`.
- `std::jthread` joins when destroyed, and `std::scoped_lock` takes several mutexes without deadlock.

**JavaScript**

- An **event loop** runs one job to completion before the next, so an `async` function is interrupted only at `await`.
- The loop empties the **microtask** queue, which holds promise reactions, before it handles the next timer or input event.
- **Workers** run in parallel and exchange messages. Memory is shared only through `SharedArrayBuffer`, coordinated with `Atomics`.

## Code

The first part of each program forces the lost update: both tasks read before either writes. A barrier, or an `await` in TypeScript, makes the bad interleaving happen on every run. The second part has four tasks add 10,000 each, holding a lock around the read and the write.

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
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt(); // Keep the interrupt visible to callers.
            throw new IllegalStateException(e);
        } catch (BrokenBarrierException e) {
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

With t tasks that each do k increments, the total work is O(tk). One lock guards every increment, so they run one after another: more cores don't reduce the time, and moving the lock between cores can make it slower than one thread. Extra memory is O(t). The TypeScript lock queues at most one step per task.

**Amdahl's law** gives the general limit. If a fraction s of a job must run serially, p processors speed it up by at most `1 / (s + (1 - s) / p)`. With s = 0.1, two processors give at most about 1.8 times, and no number of processors gives more than 10.

To scale, share less. Let each thread sum its own part and combine the results at the end.

## Common mistakes

- **Locking the write but not the check.** "If stock is above zero, subtract one" needs the lock for both.
- **Using different locks** for the same data.
- **Holding a lock during slow work** such as a network call.
- **Testing to prove safety.** A thousand clean runs don't rule out a bad interleaving.
- **Using sleeps to order threads.** Join, or wait for a signal.
- **Chaining thread-safe calls.** "Check, then insert" on a safe container still needs one atomic operation or a lock.
- **Blocking the event loop** with a long synchronous computation.

## When to use it

Use concurrency when tasks spend time waiting for disks, networks or users, or when you must stay responsive during long work. Use parallelism when CPU-bound work splits into independent parts.

Avoid both when the job is short, each step depends on the previous one, or coordination costs more than the work. Prefer the simplest form that works: independent tasks, then message passing, then locks, and only then lock-free code.
