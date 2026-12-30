// Generated test driver. Reads inputs from fd 0 and writes one record per test to fd 3.
#include <bits/stdc++.h>
#include <cxxabi.h>
#include <dlfcn.h>
#include <signal.h>
#include <stacktrace>
#include <sys/mman.h>
#include <unistd.h>

// libstdc++ has these functions for std::stacktrace, but its headers don't declare them.
extern "C" {
using BacktraceError = void (*)(void*, const char*, int);
void* __glibcxx_backtrace_create_state(const char*, int, BacktraceError, void*);
int __glibcxx_backtrace_pcinfo(void*, std::uintptr_t, int (*)(void*, std::uintptr_t, const char*, int, const char*), BacktraceError, void*);
}
//NODES//
namespace driver__ {

constexpr std::size_t maxNodes = 2'000'000;

struct Mismatch : std::runtime_error {
    using std::runtime_error::runtime_error;
};

// The newest throw, because the stack is gone by the time the driver catches it.
inline std::stacktrace thrownAt;
inline bool inTest = false;

struct Reader {
    std::string data;
    std::size_t pos = 0;

    std::string token() {
        std::size_t end = data.find(' ', pos);
        if (end == std::string::npos) end = data.size();
        std::string t = data.substr(pos, end - pos);
        pos = end + 1;
        return t;
    }
    long long integer() {
        bool negative = pos < data.size() && data[pos] == '-';
        if (negative) pos++;
        unsigned long long value = 0;
        for (; pos < data.size() && data[pos] != ' '; pos++) value = value * 10 + (data[pos] - '0');
        pos++;
        return static_cast<long long>(negative ? 0 - value : value);
    }
};

template <class T> struct Codec;

template <> struct Codec<int> {
    static int read(Reader& r) { return static_cast<int>(r.integer()); }
};
template <> struct Codec<long long> {
    static long long read(Reader& r) { return r.integer(); }
};
template <> struct Codec<bool> {
    static bool read(Reader& r) { return r.integer() == 1; }
};
template <> struct Codec<double> {
    static double read(Reader& r) { return std::strtod(r.token().c_str(), nullptr); }
};
template <> struct Codec<std::string> {
    static std::string read(Reader& r) {
        std::size_t length = 0;
        while (r.data[r.pos] != ':') length = length * 10 + (r.data[r.pos++] - '0');
        std::string s = r.data.substr(r.pos + 1, length);
        r.pos += length + 2;
        return s;
    }
};
template <class T> struct Codec<std::vector<T>> {
    static std::vector<T> read(Reader& r) {
        std::vector<T> out;
        long long n = r.integer();
        out.reserve(n);
        for (long long i = 0; i < n; i++) out.push_back(Codec<T>::read(r));
        return out;
    }
};
template <class T> struct Codec<std::optional<T>> {
    static std::optional<T> read(Reader& r) {
        if (r.integer() == 0) return std::nullopt;
        return Codec<T>::read(r);
    }
};
template <class K, class V> struct Codec<std::unordered_map<K, V>> {
    static std::unordered_map<K, V> read(Reader& r) {
        std::unordered_map<K, V> out;
        for (long long n = r.integer(); n > 0; n--) {
            K key = Codec<K>::read(r);
            out.emplace(std::move(key), Codec<V>::read(r));
        }
        return out;
    }
};

using Out = std::string;

inline void write(Out& out, bool v) { out += v ? "1 " : "0 "; }
template <class T> requires(std::is_integral_v<T> && !std::is_same_v<T, bool>)
void write(Out& out, T v) { out += std::to_string(v); out += ' '; }
template <class T> requires std::is_floating_point_v<T>
void write(Out& out, T v) {
    if (std::isnan(v)) {
        out += "nan ";
        return;
    }
    char buffer[64];
    auto end = std::to_chars(buffer, buffer + sizeof buffer, static_cast<double>(v)).ptr;
    out.append(buffer, end);
    out += ' ';
}

// Replaces invalid UTF-8 so that the byte length stays right after the result becomes JSON.
inline std::string validUTF8(const std::string& s) {
    std::string out;
    for (std::size_t i = 0; i < s.size();) {
        unsigned char c = s[i];
        std::size_t n = c < 0x80 ? 1 : c >= 0xC2 && c < 0xE0 ? 2 : c >= 0xE0 && c < 0xF0 ? 3 : c >= 0xF0 && c < 0xF5 ? 4 : 0;
        bool ok = n > 0 && i + n <= s.size();
        for (std::size_t k = 1; ok && k < n; k++) ok = (static_cast<unsigned char>(s[i + k]) & 0xC0) == 0x80;
        if (ok && n > 2) {
            unsigned char d = s[i + 1];
            ok = !(c == 0xE0 && d < 0xA0) && !(c == 0xED && d > 0x9F) && !(c == 0xF0 && d < 0x90) && !(c == 0xF4 && d > 0x8F);
        }
        if (ok) out.append(s, i, n);
        else out += "\xEF\xBF\xBD";
        i += ok ? n : 1;
    }
    return out;
}
inline void write(Out& out, const std::string& v) {
    std::string s = validUTF8(v);
    out += std::to_string(s.size());
    out += ':';
    out += s;
    out += ' ';
}
inline void write(Out& out, const char* v) { write(out, std::string(v)); }

//WRITE_NODES//
template <class T> void write(Out& out, const std::optional<T>& v);
template <class K, class V> void write(Out& out, const std::unordered_map<K, V>& v);
template <class T> void write(Out& out, const std::vector<T>& v) {
    write(out, v.size());
    if constexpr (std::is_same_v<T, bool>) {
        for (bool x : v) write(out, x);
    } else {
        for (const auto& x : v) write(out, x);
    }
}
template <class T> void write(Out& out, const std::optional<T>& v) {
    write(out, v.has_value());
    if (v) write(out, *v);
}
template <class K, class V> void write(Out& out, const std::unordered_map<K, V>& v) {
    write(out, v.size());
    for (const auto& [key, value] : v) {
        write(out, key);
        write(out, value);
    }
}

inline void writeAll(int fd, const std::string& s) {
    for (std::size_t done = 0; done < s.size();) {
        ssize_t n = ::write(fd, s.data() + done, s.size() - done);
        if (n < 0 && errno != EINTR) return;
        if (n > 0) done += n;
    }
}

inline std::string demangle(const char* name) {
    int status = 0;
    std::unique_ptr<char, void (*)(void*)> text(abi::__cxa_demangle(name, nullptr, nullptr, &status), std::free);
    return status == 0 ? text.get() : name;
}

struct Frames {
    int line = 0, count = 0;
    std::string text;
};

// Collects one source position. The library calls it for each inlined function too, which std::stacktrace leaves out.
inline int addFrame(void* data, std::uintptr_t, const char* file, int line, const char* function) {
    auto& frames = *static_cast<Frames*>(data);
    if (!file || line == 0 || !std::string_view(file).ends_with("solution.cpp") || ++frames.count > 40) return 0;
    if (frames.line == 0) frames.line = line;
    std::string name = function ? demangle(function) : "your code";
    if (auto paren = name.find('('); paren != std::string::npos && paren > 0) name.resize(paren);
    frames.text += "at " + name.substr(0, 200) + " (line " + std::to_string(line) + ")\n";
    return 0;
}

inline std::string errorBlock(const std::string& message, const std::stacktrace* trace) {
    Frames frames;
    if (trace) {
        auto ignore = [](void*, const char*, int) {};
        auto* state = __glibcxx_backtrace_create_state("/proc/self/exe", 0, ignore, nullptr);
        for (const auto& entry : *trace) __glibcxx_backtrace_pcinfo(state, entry.native_handle(), addFrame, ignore, &frames);
    }
    std::string text = message.substr(0, 2000);
    std::replace(text.begin(), text.end(), '\x1e', ' ');
    return "\n\x1e" "error " + std::to_string(frames.line) + "\n" + text + "\n\x1e\n" + frames.text.substr(0, 4000) + "\n";
}

inline void report(const std::string& message, const std::stacktrace* trace) { writeAll(2, errorBlock(message, trace)); }

[[noreturn]] inline void die(const std::string& message) {
    // A damaged heap can make the trace hang, so the program ends after two seconds in any case.
    signal(SIGALRM, SIG_DFL);
    alarm(2);
    std::cout.flush();
    std::fflush(stdout);
    auto trace = std::stacktrace::current(1, 128);
    report(message, &trace);
    _exit(134);
}

inline void onSignal(int number, siginfo_t* info, void*) {
    signal(number, SIG_DFL);
    switch (number) {
        case SIGFPE: die("Division by zero or another arithmetic error (SIGFPE)");
        case SIGABRT: die("The program aborted (SIGABRT)");
        case SIGILL: die("Illegal instruction (SIGILL). A function may be missing a return statement.");
        default: break;
    }
    pthread_attr_t attr;
    void* low = nullptr;
    std::size_t size = 0;
    if (pthread_getattr_np(pthread_self(), &attr) == 0) pthread_attr_getstack(&attr, &low, &size);
    char* address = static_cast<char*>(info->si_addr);
    if (low && address < static_cast<char*>(low) + 65536 && address > static_cast<char*>(low) - (1 << 20))
        die("Stack overflow. The recursion may never end.");
    die("Invalid memory access (SIGSEGV)");
}

inline void installHandlers() {
    constexpr std::size_t size = 1 << 20;
    stack_t alternate{};
    alternate.ss_sp = mmap(nullptr, size, PROT_READ | PROT_WRITE, MAP_PRIVATE | MAP_ANONYMOUS, -1, 0);
    alternate.ss_size = size;
    sigaltstack(&alternate, nullptr);
    struct sigaction action{};
    action.sa_sigaction = onSignal;
    action.sa_flags = SA_SIGINFO | SA_ONSTACK;
    for (int number : {SIGSEGV, SIGBUS, SIGFPE, SIGABRT, SIGILL}) sigaction(number, &action, nullptr);
}

inline bool readExactly(char* to, std::size_t count) {
    while (count > 0) {
        ssize_t n = ::read(0, to, count);
        if (n <= 0) return false;
        to += n;
        count -= n;
    }
    return true;
}

inline bool nextInput(Reader& r) {
    std::size_t length = 0;
    for (char c;;) {
        if (!readExactly(&c, 1)) return false;
        if (c == '\n') break;
        length = length * 10 + (c - '0');
    }
    r.pos = 0;
    r.data.resize(length);
    return readExactly(r.data.data(), length);
}

// Rejects a result of the wrong type at compile time but keeps its value, so a too large integer isn't cut off.
template <class Expected, class Actual> void result(Out& out, const Actual& v) {
    static_assert(std::is_convertible_v<const Actual&, Expected>, "the return type doesn't match the starter code");
    write(out, v);
}

using Clock = std::chrono::steady_clock;
inline Clock::duration spent;

struct Timer {
    Clock::time_point start = Clock::now();
    ~Timer() { spent += Clock::now() - start; }
};

template <class Run> int loop(Run run) {
    installHandlers();
    Reader reader;
    for (int index = 0; nextInput(reader); index++) {
        std::string status = "ok";
        Out out;
        spent = {};
        try {
            inTest = true;
            run(reader, out);
            if (!out.empty()) out.pop_back();
        } catch (const Mismatch& e) {
            status = "runtime_error";
            report(e.what(), nullptr);
        } catch (const std::bad_alloc& e) {
            status = "memory_limit_exceeded";
            report(e.what(), &thrownAt);
        } catch (const std::exception& e) {
            status = "runtime_error";
            report(demangle(typeid(e).name()) + ": " + e.what(), &thrownAt);
        } catch (...) {
            status = "runtime_error";
            report("The program threw a value that isn't a std::exception.", &thrownAt);
        }
        inTest = false;
        if (status != "ok") out.clear();
        std::cout.flush();
        std::cerr.flush();
        std::fflush(nullptr);
        auto micros = std::chrono::duration_cast<std::chrono::microseconds>(spent).count();
        writeAll(3, std::to_string(index) + " " + status + " " + std::to_string(micros) + " " + std::to_string(out.size()) + "\n" + out + "\n");
    }
    std::fflush(nullptr);
    _exit(0);
}

}  // namespace driver__

extern "C" [[noreturn]] void __cxa_throw(void* thrown, void* type, void (*destroy)(void*)) {
    using Throw = void (*)(void*, void*, void (*)(void*));
    static const Throw original = reinterpret_cast<Throw>(dlsym(RTLD_NEXT, "__cxa_throw"));
    if (driver__::inTest) driver__::thrownAt = std::stacktrace::current(1, 64);
    original(thrown, type, destroy);
    __builtin_unreachable();
}

namespace std {
// Replaces the library's version to explain a failed bounds check in plain words.
[[noreturn]] void __glibcxx_assert_fail(const char*, int, const char* function, const char* condition) noexcept {
    string text = condition ? condition : "", where = function ? function : "";
    string message = "Library check failed: " + text;
    if (text.find("__n < this->size()") != string::npos) message = "Index out of range in operator[]";
    else if (text.find("empty()") != string::npos) message = "front(), back() or pop on an empty container";
    else if (text.find("_M_is_engaged") != string::npos) message = "Reading an empty std::optional";
    driver__::die(message);
}
}  // namespace std

