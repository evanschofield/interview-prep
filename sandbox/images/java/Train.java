import java.util.*;
import java.util.function.*;
import java.util.stream.*;

/** Exercises the parts of javac that typical solutions use, while the image build records the ahead-of-time cache. */
class Train {
    record Edge(int to, long weight) {}

    enum State { NEW, DONE }

    sealed interface Shape permits Circle, Square {}
    record Circle(double radius) implements Shape {}
    record Square(double side) implements Shape {}

    static final class Node<T extends Comparable<T>> {
        T value;
        Node<T> left, right;
        Node(T value) { this.value = value; }
    }

    private final Map<String, List<Integer>> index = new HashMap<>();
    private final Deque<int[]> queue = new ArrayDeque<>();

    static double area(Shape shape) {
        return switch (shape) {
            case Circle c -> Math.PI * c.radius() * c.radius();
            case Square(double side) -> side * side;
        };
    }

    long shortest(List<List<Edge>> graph, int start) {
        long[] best = new long[graph.size()];
        Arrays.fill(best, Long.MAX_VALUE);
        PriorityQueue<Edge> heap = new PriorityQueue<>(Comparator.comparingLong(Edge::weight));
        heap.add(new Edge(start, 0));
        while (!heap.isEmpty()) {
            var next = heap.poll();
            if (next.weight() >= best[next.to()]) continue;
            best[next.to()] = next.weight();
            for (Edge e : graph.get(next.to())) heap.add(new Edge(e.to(), next.weight() + e.weight()));
        }
        return Arrays.stream(best).filter(x -> x < Long.MAX_VALUE).sum();
    }

    int[] count(String text) {
        for (int i = 0; i < text.length(); i++) {
            index.computeIfAbsent(text.substring(i, i + 1), k -> new ArrayList<>()).add(i);
            queue.addLast(new int[] {i, text.charAt(i) - 'a'});
        }
        BiFunction<Integer, Integer, Integer> add = Integer::sum;
        Object state = index.isEmpty() ? State.NEW : State.DONE;
        if (state instanceof State s && s == State.DONE) System.out.println("done " + s + add.apply(1, 2));
        return index.values().stream().mapToInt(List::size).sorted().toArray();
    }

    static <T extends Comparable<T>> Node<T> insert(Node<T> node, T value) {
        if (node == null) return new Node<>(value);
        if (value.compareTo(node.value) < 0) node.left = insert(node.left, value);
        else node.right = insert(node.right, value);
        return node;
    }

    public static void main(String[] args) throws Exception {
        try {
            StringBuilder out = new StringBuilder();
            for (int x : new Train().count("banana")) out.append(x).append(' ');
            String joined = Stream.of("a", "b").collect(Collectors.joining(", ", "[", "]"));
            System.out.println(out + joined + area(new Circle(1)));
        } catch (IllegalStateException | ArithmeticException e) {
            throw new RuntimeException(e);
        } finally {
            insert(null, 3);
        }
    }
}
