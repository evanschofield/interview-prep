---
id: lesson-093
slug: networking
title: Networking
section: core-cs
order: 4
summary: How bytes get from one program to another, how TCP makes an unreliable network look like an ordered stream, and when to use UDP.
minutes: 9
has_code: true
related_lessons: [http, tls, processes-and-threads, consistency-and-cap]
related_problems: []
rapid_fire_topics: [networking]
self_check:
  - question: A client writes 100 bytes and then 50 bytes to a TCP connection. What can the server's reads return?
    answer: Any split of the same 150 bytes in the same order, such as one read of 150, or reads of 30 and 120. TCP keeps no boundary between writes, so the application must mark where each message ends.
  - question: Why does opening a TCP connection take three segments rather than two?
    answer: Each side picks a starting sequence number and needs confirmation that the other received it. The third segment confirms the server's number, and lets the server reject an old, duplicated connection request.
  - question: How do flow control and congestion control differ?
    answer: Flow control protects the receiver, which advertises how much more it can accept. Congestion control protects the network, using a window that the sender adjusts from signs of loss or delay. The sender obeys the smaller of the two.
  - question: A request times out. What do you know about whether the server acted on it?
    answer: Nothing. The request or the reply can have been lost or delayed. Retry only if repeating the action is safe, for example because the request carries an ID that the server remembers.
---

**Networking** moves bytes between programs on different machines. The network in between can lose, delay, duplicate and reorder the pieces, and **protocols** are the agreements that cope with that.

Interviewers ask because most systems are programs talking over a network, and because a slow or failing one is hard to debug without knowing what each layer promises.

## Intuition

A gardener dictates a long seed order to a nursery over a bad phone line. She counts the letters as she goes and says where each piece starts. Some pieces drop out, and others arrive twice after a redial.

The clerk files each piece by its position. After every piece, he says which letter he is waiting for, counting from 0: "I'm waiting for letter 9." That means that letters 0 to 8 arrived **with no gaps**. If a piece is missing, he keeps asking for the same letter, however much arrives after it. The gardener repeats from there.

This is the core of **TCP**, the Transmission Control Protocol. Every byte has a sequence number, and the receiver acknowledges the next byte that it expects.

```text
sender                               receiver
 bytes 0-8    ---------------------->           ack 9
 bytes 9-14   ------X  lost
 bytes 15-21  ---------------------->  (held)   ack 9
 bytes 9-14   ----- sent again ----->           ack 22
```

## How it works

### Layers

| Layer | Job | Examples |
|---|---|---|
| Application | What the messages mean | HTTP, DNS |
| Transport | Delivery between programs, identified by **ports** | TCP, UDP |
| Internet | Delivery between machines, identified by **IP addresses** | IPv4, IPv6 |
| Link | Delivery across one hop | Ethernet, Wi-Fi |

Each layer wraps the data of the one above with its own header. A **socket** is your program's handle for one end of the transport layer. A TCP connection is identified by the two addresses and the two ports, so one server port can hold many connections. A server that listens only on `127.0.0.1` accepts connections from its own machine and no other.

### Finding the address

The **Domain Name System** (DNS) turns a name into addresses. Your machine asks a **resolver**. With nothing cached, it asks a root server, which refers it to the servers for the top-level domain, which refer it to the servers for your domain. A busy resolver usually has the top-level servers cached and starts further down. Each record has a **time to live** (TTL) that limits how long it may be cached, so a change isn't seen everywhere at once.

### TCP and UDP

| | TCP | UDP |
|---|---|---|
| Unit | A stream of bytes | Separate **datagrams** |
| Lost data | Sent again | Stays lost |
| Order | Preserved | Not guaranteed |
| Setup | A handshake | None |
| Fits | Web pages, files, databases | DNS lookups, live audio, protocols that add their own reliability |

### Opening and closing

The **three-way handshake** sends `SYN`, then `SYN-ACK`, then `ACK`. It exchanges both starting sequence numbers and confirms them. Data usually follows after one round trip.

The third segment also protects the server. An old, duplicated `SYN` can arrive long after its connection ended. The server answers it, but the client isn't trying to connect, so it replies with a reset instead of `ACK`.

Each side closes its own direction with a `FIN`. The side that closes first then waits in the `TIME-WAIT` state, so that late segments die out and a lost final acknowledgment can be sent again.

### Loss and speed

The sender keeps each byte until it is acknowledged. It sends it again when a **retransmission timer** expires, or sooner: three duplicate acknowledgments suggest that one segment is missing (**fast retransmit**).

Two limits set how much may be unacknowledged:

- **Flow control:** the receiver advertises a **window**, the room that it has left.
- **Congestion control:** the sender keeps a **congestion window** for the network. It grows quickly at first (**slow start**), then carefully, and shrinks on signs of congestion.

Because TCP delivers in order, one lost segment holds back everything behind it, even data for an unrelated request on the same connection. This is **head-of-line blocking**. **QUIC**, which runs over UDP and carries HTTP/3, has several independent streams, so a loss delays only the streams whose data it held. The streams still share one congestion window, and HTTP/3's header compression can make one wait for another.

### What happens when you open a web address

1. The browser parses the address and checks its caches.
2. It resolves the host name with DNS.
3. It opens a connection, with TCP and then [TLS](/learn/tls) for HTTPS, or with QUIC, which combines the two.
4. It sends an [HTTP](/learn/http) request. A load balancer or cache may answer before an application server does.
5. It reads the response and fetches the other resources that the page names.

When it is slow or fails, time each step in order:

- **Name:** does it resolve, and how quickly?
- **Connect:** *refused* means that something answered quickly with a reset, usually because nothing listens on the port. A *timeout* means that nothing answered: check the address, routes and firewalls, and whether the host is up.
- **TLS:** does the handshake succeed?
- **First byte:** a long wait after sending usually points at the server or what it calls.
- **Transfer:** a long download points at size or bandwidth.

## Code

TCP gives your program a stream without message boundaries. This receiver reassembles pieces that arrive out of order and twice, and then splits the stream into lines. The text is ASCII, so one character is one byte. The program assumes that a repeated piece is identical to the first copy. Real TCP also handles overlapping pieces.

```python
class Receiver:
    def __init__(self):
        self.expected = 0   # Next byte of the stream.
        self.held = {}      # Pieces that wait for a gap to fill.
        self.partial = ""   # The start of an unfinished line.

    def receive(self, start, piece):
        if start >= self.expected:
            self.held[start] = piece
        while self.expected in self.held:
            ready = self.held.pop(self.expected)
            self.expected += len(ready)
            self.partial += ready
        *lines, self.partial = self.partial.split("\n")
        return lines


receiver = Receiver()
for start, piece in [(0, "kale 3\nle"), (15, "bean 5\n"), (9, "ek 12\n"), (9, "ek 12\n")]:
    orders = ", ".join(receiver.receive(start, piece)) or "none"
    print(f"at {start}: ack {receiver.expected}, orders: {orders}")
```

```java
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class Main {
    static class Receiver {
        private int expected = 0;
        private final Map<Integer, String> held = new HashMap<>();
        private final StringBuilder partial = new StringBuilder();

        List<String> receive(int start, String piece) {
            if (start >= expected) held.put(start, piece);
            String ready;
            while ((ready = held.remove(expected)) != null) {
                expected += ready.length();
                partial.append(ready);
            }
            List<String> lines = new ArrayList<>();
            int end;
            while ((end = partial.indexOf("\n")) >= 0) {
                lines.add(partial.substring(0, end));
                partial.delete(0, end + 1);
            }
            return lines;
        }
    }

    public static void main(String[] args) {
        Receiver receiver = new Receiver();
        int[] starts = {0, 15, 9, 9};
        String[] pieces = {"kale 3\nle", "bean 5\n", "ek 12\n", "ek 12\n"};
        for (int i = 0; i < starts.length; i++) {
            String orders = String.join(", ", receiver.receive(starts[i], pieces[i]));
            if (orders.isEmpty()) orders = "none";
            System.out.println("at " + starts[i] + ": ack " + receiver.expected + ", orders: " + orders);
        }
    }
}
```

```cpp
#include <iostream>
#include <map>
#include <string>
#include <utility>
#include <vector>

class Receiver {
public:
    std::size_t expected = 0;

    std::vector<std::string> receive(std::size_t start, const std::string& piece) {
        if (start >= expected) held_[start] = piece;
        for (auto found = held_.find(expected); found != held_.end(); found = held_.find(expected)) {
            expected += found->second.size();
            partial_ += found->second;
            held_.erase(found);
        }
        std::vector<std::string> lines;
        for (auto end = partial_.find('\n'); end != std::string::npos; end = partial_.find('\n')) {
            lines.push_back(partial_.substr(0, end));
            partial_.erase(0, end + 1);
        }
        return lines;
    }

private:
    std::map<std::size_t, std::string> held_;
    std::string partial_;
};

int main() {
    Receiver receiver;
    const std::vector<std::pair<std::size_t, std::string>> arrivals{
        {0, "kale 3\nle"}, {15, "bean 5\n"}, {9, "ek 12\n"}, {9, "ek 12\n"}};
    for (const auto& [start, piece] : arrivals) {
        std::string orders;
        for (const auto& line : receiver.receive(start, piece)) {
            if (!orders.empty()) orders += ", ";
            orders += line;
        }
        std::cout << "at " << start << ": ack " << receiver.expected
                  << ", orders: " << (orders.empty() ? "none" : orders) << "\n";
    }
}
```

```typescript
class Receiver {
  expected = 0;
  private held = new Map<number, string>();
  private partial = "";

  receive(start: number, piece: string): string[] {
    if (start >= this.expected) this.held.set(start, piece);
    let ready: string | undefined;
    while ((ready = this.held.get(this.expected)) !== undefined) {
      this.held.delete(this.expected);
      this.expected += ready.length;
      this.partial += ready;
    }
    const lines = this.partial.split("\n");
    this.partial = lines.pop() ?? "";
    return lines;
  }
}

const receiver = new Receiver();
const arrivals: [number, string][] = [
  [0, "kale 3\nle"], [15, "bean 5\n"], [9, "ek 12\n"], [9, "ek 12\n"],
];
for (const [start, piece] of arrivals) {
  const orders = receiver.receive(start, piece).join(", ") || "none";
  console.log(`at ${start}: ack ${receiver.expected}, orders: ${orders}`);
}
```

All four print:

```text
at 0: ack 9, orders: kale 3
at 15: ack 9, orders: none
at 9: ack 22, orders: leek 12, bean 5
at 9: ack 22, orders: none
```

A newline works as a **delimiter** only if it can't occur inside a message. The other common choice is to send each message's length first. In both, set a maximum size, or a peer can make you buffer without end.

## Cost

Time on a network is mostly **latency**, the delay of each trip, plus size divided by **bandwidth**. For a small request, round trips dominate: a new TCP connection costs one before the request, and DNS and TLS add more. Reusing connections avoids paying again.

In the program, looking up the next piece is O(1) on average with a hash map and O(log m) with C++'s ordered map, for m held pieces. Each call also copies and searches the unfinished text, so a long line that arrives in tiny pieces costs quadratic time in its length. Remembering how far you have searched fixes that where appending is cheap. Java and C++ also shift the remaining text after each line that they cut off.

## Common mistakes

- **Assuming one read returns one message.** It works on your machine and fails under load.
- **Waiting without a timeout.** A silent peer then holds your thread or connection forever. A timeout doesn't tell you whether the other side acted.
- **Retrying at once, without limit.** Back off with random delays, so that clients don't return together.
- **Opening a connection for every request.**
- **Treating an acknowledgment as proof of processing.** It shows that the other TCP stack received the bytes, not that the application acted on them.

## When to use it

Use TCP, usually through HTTP, when every byte matters. Choose UDP when a late packet is worthless, as in a live call, or when a protocol such as QUIC or DNS manages its own retries. Don't build reliability on UDP yourself unless you need something that the existing protocols can't give you: congestion control is easy to get wrong.
