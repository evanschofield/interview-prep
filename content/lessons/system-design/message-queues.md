---
id: lesson-078
slug: message-queues
title: Message queues
section: system-design
order: 9
summary: Hand work to another process through a queue or log, and stay correct when messages repeat, wait or arrive out of order.
minutes: 9
has_code: true
related_lessons: [reliability, api-design, choosing-a-database]
related_problems: []
rapid_fire_topics: [distributed-systems]
self_check:
  - question: A consumer charges an account and crashes before it acknowledges the message. What happens, and what must the consumer do?
    answer: The broker delivers the message again. The consumer must record the message ID in the same transaction as the charge, under a unique constraint, so that the repeat changes nothing.
  - question: A producer commits an order to the database and then publishes a message. What can go wrong, and what is the fix?
    answer: It can crash between the two, so the message is never sent. Write an outbox row in the same transaction and let a relay publish it, accepting that the relay can publish twice.
  - question: Messages arrive at 50 per second and consumers finish 40 per second. What happens after 10 minutes, and does a bigger queue help?
    answer: 6,000 messages are waiting, and the oldest wait grows. A bigger queue only delays the failure. Add consumer capacity if the bottleneck allows, or reject or drop work.
  - question: You use a partitioned log and need the events of one machine in order. What do you do?
    answer: Use the machine ID as the partition key, so they share a partition, and process that partition in order. There is no order across partitions, and moving a failed message aside breaks the order for its key.
---

A **message queue** holds messages that one program, the **producer**, leaves for another, the **consumer**. The server that holds them is the **broker**.

Interviewers ask because queues absorb spikes and separate slow work from requests, and because they bring duplicates, delays and reordering with them.

## Intuition

Apartment buildings share laundry rooms. When a washing machine finishes, its controller reports the cycle, and the resident's account is charged.

```text
[ machine ] --> [ queue: m1 m2 m3 ] --> [ billing consumer ] --> [ accounts ]
```

Without the queue, a billing service that is down for an hour loses charges, unless every machine stores and retries them. With it, reports wait.

## How it works

### Queue or log

In a **work queue**, such as a RabbitMQ queue or Amazon SQS, each message goes to one consumer and is removed after that consumer **acknowledges** it. Several consumers share the work.

In a **log**, such as Apache Kafka, messages stay for a retention period, whether read or not. A topic is split into **partitions**. Within a classic **consumer group**, each partition is read by one consumer at a time, which records its position, the **offset**. Another group can read the same messages for another purpose, or replay them. Kafka 4.2 also has production-ready **share groups**, whose consumers share a partition, so don't rely on processing order there.

### When to acknowledge

- Acknowledge **before** the work: a crash loses it. This is **at-most-once**.
- Acknowledge **after** the work: a crash repeats it. This is **at-least-once**, and the usual choice.

SQS hides a received message for a **visibility timeout**, 30 seconds by default. If the consumer doesn't delete it in time, another can receive it, even while the first is still working. RabbitMQ returns unacknowledged messages to the queue when a consumer's connection closes.

### "Exactly once"

A network can't tell a sender whether a lost reply means lost work, so brokers that claim "exactly once" do so within limits. Kafka's producer, idempotent by default, stops its own retries from writing duplicates into the log, and Kafka transactions can commit results and offsets together, within Kafka. An SQS FIFO queue drops a resent message with the same deduplication ID within 5 minutes. Neither makes a charge in your database happen once. You do that.

## Code

The consumer dies once while handling `m2`, and the broker delivers `m2` again. The correct total is 1,000 cents.

```python
def handle(strategy, message, state, crash):
    """Return True to acknowledge, False if the consumer died first."""
    message_id, cents = message
    if strategy != "no check" and message_id in state["seen"]:
        return True
    if strategy == "mark before charging":
        state["seen"].add(message_id)
        if crash:
            return False
        state["total"] += cents
        return True
    if strategy == "mark and charge together":  # one database transaction
        state["seen"].add(message_id)
        state["total"] += cents
        return not crash
    state["total"] += cents
    if crash:
        return False
    state["seen"].add(message_id)
    return True


def consume(strategy):
    queue = [("m1", 300), ("m2", 400), ("m3", 300)]
    state = {"total": 0, "seen": set()}
    crashed = False
    while queue:
        crash = queue[0][0] == "m2" and not crashed  # dies once, on m2
        if handle(strategy, queue[0], state, crash):
            queue.pop(0)  # acknowledged, so the broker removes it
        else:
            crashed = True  # not acknowledged, so it is delivered again
    return state["total"]


for name in ("no check", "mark after charging", "mark before charging",
             "mark and charge together"):
    print(f"{name}: {consume(name)} cents")
```

```java
import java.util.ArrayDeque;
import java.util.Deque;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

public class Main {
    record Message(String id, int cents) {}

    static final class State {
        int total;
        final Set<String> seen = new HashSet<>();
    }

    /** Returns true to acknowledge, false if the consumer died first. */
    static boolean handle(String strategy, Message message, State state, boolean crash) {
        if (!strategy.equals("no check") && state.seen.contains(message.id())) return true;
        if (strategy.equals("mark before charging")) {
            state.seen.add(message.id());
            if (crash) return false;
            state.total += message.cents();
            return true;
        }
        if (strategy.equals("mark and charge together")) {  // one database transaction
            state.seen.add(message.id());
            state.total += message.cents();
            return !crash;
        }
        state.total += message.cents();
        if (crash) return false;
        state.seen.add(message.id());
        return true;
    }

    static int consume(String strategy) {
        Deque<Message> queue = new ArrayDeque<>(List.of(
                new Message("m1", 300), new Message("m2", 400), new Message("m3", 300)));
        State state = new State();
        boolean crashed = false;
        while (!queue.isEmpty()) {
            boolean crash = queue.peek().id().equals("m2") && !crashed;  // dies once, on m2
            if (handle(strategy, queue.peek(), state, crash)) {
                queue.remove();  // acknowledged, so the broker removes it
            } else {
                crashed = true;  // not acknowledged, so it is delivered again
            }
        }
        return state.total;
    }

    public static void main(String[] args) {
        for (String name : new String[] {"no check", "mark after charging",
                "mark before charging", "mark and charge together"}) {
            System.out.println(name + ": " + consume(name) + " cents");
        }
    }
}
```

```cpp
#include <deque>
#include <initializer_list>
#include <iostream>
#include <string>
#include <unordered_set>

struct Message {
    std::string id;
    int cents;
};

struct State {
    int total = 0;
    std::unordered_set<std::string> seen;
};

// Returns true to acknowledge, false if the consumer died first.
bool handle(const std::string& strategy, const Message& message, State& state, bool crash) {
    if (strategy != "no check" && state.seen.count(message.id) > 0) return true;
    if (strategy == "mark before charging") {
        state.seen.insert(message.id);
        if (crash) return false;
        state.total += message.cents;
        return true;
    }
    if (strategy == "mark and charge together") {  // one database transaction
        state.seen.insert(message.id);
        state.total += message.cents;
        return !crash;
    }
    state.total += message.cents;
    if (crash) return false;
    state.seen.insert(message.id);
    return true;
}

int consume(const std::string& strategy) {
    std::deque<Message> queue = {{"m1", 300}, {"m2", 400}, {"m3", 300}};
    State state;
    bool crashed = false;
    while (!queue.empty()) {
        const bool crash = queue.front().id == "m2" && !crashed;  // dies once, on m2
        if (handle(strategy, queue.front(), state, crash)) {
            queue.pop_front();  // acknowledged, so the broker removes it
        } else {
            crashed = true;  // not acknowledged, so it is delivered again
        }
    }
    return state.total;
}

int main() {
    for (const char* name : {"no check", "mark after charging",
                             "mark before charging", "mark and charge together"}) {
        std::cout << name << ": " << consume(name) << " cents\n";
    }
}
```

```typescript
type Message = [id: string, cents: number];
type State = { total: number; seen: Set<string> };

/** Returns true to acknowledge, false if the consumer died first. */
function handle(strategy: string, [id, cents]: Message, state: State, crash: boolean): boolean {
  if (strategy !== "no check" && state.seen.has(id)) return true;
  if (strategy === "mark before charging") {
    state.seen.add(id);
    if (crash) return false;
    state.total += cents;
    return true;
  }
  if (strategy === "mark and charge together") { // one database transaction
    state.seen.add(id);
    state.total += cents;
    return !crash;
  }
  state.total += cents;
  if (crash) return false;
  state.seen.add(id);
  return true;
}

function consume(strategy: string): number {
  const queue: Message[] = [["m1", 300], ["m2", 400], ["m3", 300]];
  const state: State = { total: 0, seen: new Set() };
  let crashed = false;
  while (queue.length > 0) {
    const crash = queue[0][0] === "m2" && !crashed; // dies once, on m2
    if (handle(strategy, queue[0], state, crash)) {
      queue.shift(); // acknowledged, so the broker removes it
    } else {
      crashed = true; // not acknowledged, so it is delivered again
    }
  }
  return state.total;
}

for (const name of ["no check", "mark after charging", "mark before charging",
  "mark and charge together"]) {
  console.log(`${name}: ${consume(name)} cents`);
}
```

All four print:

```text
no check: 1400 cents
mark after charging: 1400 cents
mark before charging: 600 cents
mark and charge together: 1000 cents
```

Recording the ID separately fails both ways: after the charge it can double it, and before the charge it can lose it. In a database, "together" means one transaction, with the message ID under a unique constraint, so that two consumers at once can't both succeed. Let the producer assign the ID, such as a cycle number from the machine: a message that is published twice can get two different broker IDs. For a call to an outside service, pass an [idempotency key](/learn/api-design) instead.

Each delivery takes O(1) time on average here (a hash set), and the set grows with the number of messages. Delete old IDs only after no redelivery or replay can bring them back.

## How it fails

### The message that was never sent

1. A resident pays a top-up, and the service commits it.
2. The service crashes before it publishes "balance changed".
3. The database is right, and every consumer is unaware.

Use an outbox, described in [choosing a database](/learn/choosing-a-database): commit the message as a row with the change, and publish it from there until the broker confirms. That can publish twice, which your consumers already handle. Find unsent rows by a mark on each row, not by "IDs after the last one I saw": a lower ID can commit later and be skipped.

### Order

Kafka keeps order within a partition, not across a topic. A queue with several consumers can finish messages out of order, and a redelivery can too. So "cycle started" may be processed after "cycle finished". Choose the machine as the partition key, or give each event a per-machine sequence number and ignore older ones. The latter works for events that replace state, not for events that must all be applied, and only if the number never restarts, for example when a controller is replaced.

### The poison message

One malformed message fails, returns and fails again, forever, and in an ordered partition it blocks everything behind it. After a few attempts, with [backoff](/learn/reliability), move it to a **dead-letter queue**. Alarm on it, fix the cause and replay. Moving it aside breaks order for its key. A retention period still applies there: in an SQS standard queue, a message's age counts from when it was first sent.

### The backlog

1. Arrivals reach 50 per second while consumers finish 40.
2. The queue grows by 10 per second, 36,000 messages in an hour.
3. A new charge now waits behind 36,000 others, or 36,000 / 40 = 900 seconds. After four hours it waits an hour, and in the end the broker fills its disk or expires messages.

A queue moves a spike in time; it doesn't add capacity. Alarm on the **age of the oldest message**, set a length limit, and decide what happens at the limit: slow the producer, reject, or drop what has lost its value. Before adding consumers, check that the database behind them isn't the limit. In a classic Kafka consumer group, consumers beyond the partition count sit idle. Choose enough partitions at the start: adding more changes where keys go (from 6 to 8 with hash modulo, 75% move), so old and new events of one machine can be processed out of order. To add them safely, stop producing until consumers have caught up, or move to a new topic.

## Cost

A broker is one more system to run, secure and monitor. Work becomes **eventually** done, so users may need a "pending" state. Debugging follows one action across processes. Durable publishing waits for the broker to store the message, often on several copies, which adds latency.

## Questions that follow

- **"Which delivery guarantee?"** Say at-least-once and how the consumer ignores repeats.
- **"What if the broker is down?"** The outbox holds messages; say how long it can.
- **"How do you scale consumers?"** More consumers for a queue, more partitions for a log.

## Common mistakes

- **Saying "exactly once" with no mechanism.**
- **Acknowledging on receipt** without meaning to lose work.
- **Putting large files in messages.** Store the file and send its name.
- **A dead-letter queue that nobody reads.**

## When to use it

Use one when work can happen after the reply, when producers and consumers must fail independently, or when spikes exceed what the consumer handles. Use a log when several systems need the same events or a replay.

Don't, when the caller needs the result now, or when a table of pending jobs in your existing database is enough: at a few jobs per second, it usually is, and it commits with your data.
