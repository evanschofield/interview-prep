// Generated test driver. Reads inputs from fd 0 and writes one record per test to fd 3.
import java.io.ByteArrayOutputStream;
import java.io.EOFException;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

//NODES//

final class Driver__ {
    static final int MAX_NODES = 2_000_000;
    static long spent;

    static final class Mismatch extends RuntimeException {
        Mismatch(String message) { super(message); }
    }

    record T(String kind, T of, T value) {
        T(String kind) { this(kind, null, null); }

        String label() {
            return switch (kind) {
                case "bool" -> "boolean";
                case "float" -> "double";
                case "string" -> "String";
                case "graph" -> "int[][]";
                case "linked_list" -> "ListNode";
                case "binary_tree" -> "TreeNode";
                case "nullable" -> of.boxed();
                case "map" -> "Map<" + of.boxed() + ", " + value.boxed() + ">";
                case "list" -> switch (of.kind) {
                    case "int", "long", "float", "bool" -> of.label() + "[]";
                    case "list" -> of.of.kind.equals("int") ? "int[][]" : "List<" + of.boxed() + ">";
                    default -> "List<" + of.boxed() + ">";
                };
                default -> kind;
            };
        }

        String boxed() {
            return switch (kind) {
                case "int" -> "Integer";
                case "long" -> "Long";
                case "float" -> "Double";
                case "bool" -> "Boolean";
                default -> label();
            };
        }
    }

    static final T INT = new T("int");
    static final T INTS = new T("list", INT, null);
    static final T NULLABLE_INTS = new T("list", new T("nullable", INT, null), null);

    static final class Reader {
        final byte[] data;
        int pos;

        Reader(byte[] data) { this.data = data; }

        String token() {
            int start = pos;
            int end = start;
            while (end < data.length && data[end] != ' ') end++;
            pos = end + 1;
            return new String(data, start, end - start, StandardCharsets.ISO_8859_1);
        }

        long integer() {
            boolean negative = data[pos] == '-';
            if (negative) pos++;
            // Accumulating negatively keeps Long.MIN_VALUE in range.
            long value = 0;
            while (pos < data.length && data[pos] != ' ') value = value * 10 - (data[pos++] - '0');
            pos++;
            return negative ? value : -value;
        }

        int count() { return (int) integer(); }

        String string() {
            int length = 0;
            while (data[pos] != ':') length = length * 10 + data[pos++] - '0';
            String s = new String(data, pos + 1, length, StandardCharsets.UTF_8);
            pos += length + 2;
            return s;
        }
    }

    static Object decode(T t, Reader r) {
        switch (t.kind) {
            case "int": return (int) r.integer();
            case "long": return r.integer();
            case "float": return Double.parseDouble(r.token());
            case "bool": return r.integer() == 1;
            case "string": return r.string();
            case "nullable": return r.integer() == 1 ? decode(t.of, r) : null;
            case "list": return decodeList(t.of, r);
            case "graph": return decodeList(INTS, r);
            case "map": {
                int n = r.count();
                Map<Object, Object> out = new HashMap<>();
                for (int i = 0; i < n; i++) {
                    Object key = decode(t.of, r);
                    out.put(key, decode(t.value, r));
                }
                return out;
            }
//DECODE_NODES//
            default: throw new IllegalStateException(t.kind);
        }
    }

    static Object decodeList(T item, Reader r) {
        int n = r.count();
        switch (item.kind) {
            case "int": {
                int[] out = new int[n];
                for (int i = 0; i < n; i++) out[i] = (int) r.integer();
                return out;
            }
            case "long": {
                long[] out = new long[n];
                for (int i = 0; i < n; i++) out[i] = r.integer();
                return out;
            }
            case "float": {
                double[] out = new double[n];
                for (int i = 0; i < n; i++) out[i] = Double.parseDouble(r.token());
                return out;
            }
            case "bool": {
                boolean[] out = new boolean[n];
                for (int i = 0; i < n; i++) out[i] = r.integer() == 1;
                return out;
            }
            default: {
                if (item.kind.equals("list") && item.of.kind.equals("int")) {
                    int[][] out = new int[n][];
                    for (int i = 0; i < n; i++) out[i] = (int[]) decodeList(item.of, r);
                    return out;
                }
                List<Object> out = new ArrayList<>(n);
                for (int i = 0; i < n; i++) out.add(decode(item, r));
                return out;
            }
        }
    }

    static Mismatch mismatch(T t, Object v) {
        return new Mismatch("Expected a return value of type " + t.label() + ", but got "
            + (v == null ? "null" : v.getClass().getSimpleName()) + ".");
    }

    static void encode(T t, Object v, StringBuilder out) {
        switch (t.kind) {
            case "int", "long", "float" -> {
                if (!(v instanceof Number)) throw mismatch(t, v);
                if (v instanceof Double || v instanceof Float) {
                    double d = ((Number) v).doubleValue();
                    out.append(Double.isNaN(d) ? "nan" : Double.isInfinite(d) ? (d > 0 ? "inf" : "-inf") : Double.toString(d));
                } else {
                    out.append(v);
                }
                out.append(' ');
            }
            case "bool" -> {
                if (!(v instanceof Boolean b)) throw mismatch(t, v);
                out.append(b ? "1 " : "0 ");
            }
            case "string" -> {
                if (!(v instanceof String s)) throw mismatch(t, v);
                byte[] bytes = s.getBytes(StandardCharsets.UTF_8);
                out.append(bytes.length).append(':').append(new String(bytes, StandardCharsets.UTF_8)).append(' ');
            }
            case "nullable" -> {
                if (v == null) {
                    out.append("0 ");
                } else {
                    out.append("1 ");
                    encode(t.of, v, out);
                }
            }
            case "graph" -> encodeList(t, INTS, v, out);
            case "list" -> encodeList(t, t.of, v, out);
            case "map" -> {
                if (!(v instanceof Map<?, ?> map)) throw mismatch(t, v);
                out.append(map.size()).append(' ');
                for (Map.Entry<?, ?> e : map.entrySet()) {
                    encode(t.of, e.getKey(), out);
                    encode(t.value, e.getValue(), out);
                }
            }
//ENCODE_NODES//
            default -> throw new IllegalStateException(t.kind);
        }
    }

    static void encodeList(T t, T item, Object v, StringBuilder out) {
        if (v instanceof List<?> list) {
            out.append(list.size()).append(' ');
            for (Object x : list) encode(item, x, out);
        } else if (v != null && v.getClass().isArray()) {
            int n = java.lang.reflect.Array.getLength(v);
            out.append(n).append(' ');
            if (v instanceof int[] ints) {
                for (int x : ints) out.append(x).append(' ');
            } else {
                for (int i = 0; i < n; i++) encode(item, java.lang.reflect.Array.get(v, i), out);
            }
        } else {
            throw mismatch(t, v);
        }
    }

    // Writes the error to stderr as a block that the backend can parse, with frames from the user's file only.
    static void report(Throwable e) {
        int line = 0;
        int count = 0;
        StringBuilder trace = new StringBuilder();
        for (StackTraceElement f : e.getStackTrace()) {
            String owner = f.getClassName();
            if (owner.contains(".") || owner.startsWith("Driver__") || f.getLineNumber() <= 0 || ++count > 40) continue;
            if (line == 0) line = f.getLineNumber();
            String method = f.getMethodName().replaceAll("^lambda\\$(.*)\\$\\d+$", "$1");
            trace.append("at ").append(owner).append('.').append(method).append(" (line ").append(f.getLineNumber()).append(")\n");
        }
        String message;
        try {
            message = e instanceof Mismatch ? e.getMessage() : e.toString().replaceFirst("^java\\.(lang|util)\\.", "");
        } catch (Throwable ignored) {
            message = e.getClass().getSimpleName();
        }
        if (message.length() > 2000) message = message.substring(0, 2000);
        System.err.print("\n\u001eerror " + line + "\n" + message.replace('\u001e', ' ') + "\n\u001e\n" + trace + "\n");
    }

    static int header(InputStream in) throws IOException {
        int length = 0;
        for (int b = in.read(); b != '\n'; b = in.read()) {
            if (b < 0) return -1;
            length = length * 10 + b - '0';
        }
        return length;
    }

    static void loop(OutputStream results) throws IOException {
        InputStream in = System.in;
        for (int index = 0; ; index++) {
            int length = header(in);
            if (length < 0) return;
            byte[] input = in.readNBytes(length);
            if (input.length != length) throw new EOFException();
            String status = "ok";
            byte[] output = new byte[0];
            spent = 0;
            try {
                StringBuilder out = new StringBuilder();
                run(new Reader(input), out);
                if (!out.isEmpty()) out.setLength(out.length() - 1);
                output = out.toString().getBytes(StandardCharsets.UTF_8);
            } catch (Throwable e) {
                status = e instanceof OutOfMemoryError ? "memory_limit_exceeded" : "runtime_error";
                report(e);
            }
            System.out.flush();
            System.err.flush();
            ByteArrayOutputStream record = new ByteArrayOutputStream(output.length + 64);
            record.writeBytes((index + " " + status + " " + spent / 1000 + " " + output.length + "\n").getBytes(StandardCharsets.UTF_8));
            record.writeBytes(output);
            record.write('\n');
            record.writeTo(results);
        }
    }

    public static void main(String[] args) throws Exception {
        OutputStream results = new FileOutputStream("/dev/fd/3");
        // Enough for deep recursion. Overflowing it takes the JVM about five times as much memory, which must fit the limit.
        Thread thread = new Thread(null, () -> {
            try {
                loop(results);
                Runtime.getRuntime().halt(0);
            } catch (Throwable e) {
                Runtime.getRuntime().halt(70);
            }
        }, "main", 32L << 20);
        thread.start();
        thread.join();
    }

