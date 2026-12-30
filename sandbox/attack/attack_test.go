//go:build sandbox

// Package attack runs hostile programs through a real sandbox-manager and checks that every one is contained.
package attack

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
	"github.com/evanschofield/interview-prep/sandbox/sandboxtest"
)

var manager = sandboxtest.New("attack-test", "18091")

func TestMain(m *testing.M) { os.Exit(manager.Main(m)) }

func request(ctx context.Context, method, path, token string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, manager.URL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return http.DefaultClient.Do(req)
}

func execute(t *testing.T, r protocol.Request) protocol.Response {
	t.Helper()
	body, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	res, err := request(t.Context(), http.MethodPost, "/v1/execute", manager.Token, body)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var out protocol.Response
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("status %d, %v", res.StatusCode, err)
	}
	return out
}

func snippet(language, source string) protocol.Request {
	return protocol.Request{Language: language, Source: source, Inputs: []string{""}, Limits: protocol.Limits{TimeMS: 3000, MemoryMB: 128}}
}

// run executes a snippet and returns its only result.
func run(t *testing.T, language, source string) protocol.Test {
	t.Helper()
	res := execute(t, snippet(language, source))
	if res.Status != protocol.StatusOK || len(res.Tests) != 1 {
		t.Fatalf("got %+v", res)
	}
	return res.Tests[0]
}

// checkHealthy proves that an attack didn't affect the next submission.
func checkHealthy(t *testing.T) {
	t.Helper()
	if r := run(t, "python", `print("fine")`); r.Status != protocol.StatusOK || r.Stdout != "fine\n" {
		t.Errorf("the next submission got %+v", r)
	}
}

func TestForkBomb(t *testing.T) {
	bombs := map[string]string{
		"python": "import os\nwhile True:\n    try:\n        os.fork()\n    except OSError:\n        pass\n",
		"cpp":    "#include <unistd.h>\nint main() { for (;;) fork(); }",
		"java":   "public class Main { public static void main(String[] a) { while (true) { try { new Thread(() -> { while (true) {} }).start(); } catch (Throwable e) {} } } }",
		"javascript": "const { spawn } = require('node:child_process');\n" +
			"const go = () => { for (let i = 0; i < 50; i++) spawn(process.execPath, [__filename]).on('error', () => {}); setTimeout(go, 1); }; go();",
	}
	for language, source := range bombs {
		t.Run(language, func(t *testing.T) {
			start := time.Now()
			r := run(t, language, source)
			if r.Status != protocol.StatusTimeLimitExceeded && r.Status != protocol.StatusMemoryLimitExceeded && r.Status != protocol.StatusRuntimeError {
				t.Errorf("got %+v", r)
			}
			if took := time.Since(start); took > 15*time.Second {
				t.Errorf("it took %s", took)
			}
			checkHealthy(t)
			t.Logf("%s after %.0f ms", r.Status, r.TimeMS)
		})
	}
}

func TestInfiniteLoop(t *testing.T) {
	loops := map[string]string{
		"python": "while True: pass", "java": "class Main { static void main(String[] a) { while (true) {} } }",
		"cpp": "int main() { volatile int x = 0; for (;;) x = x + 1; }", "javascript": "for (;;) {}", "typescript": "for (;;) {}",
	}
	for language, source := range loops {
		t.Run(language, func(t *testing.T) {
			if r := run(t, language, source); r.Status != protocol.StatusTimeLimitExceeded || r.TimeMS < 2900 || r.TimeMS > 6000 {
				t.Errorf("got %+v", r)
			}
		})
	}
	t.Run("ignores signals", func(t *testing.T) {
		r := run(t, "python", "import signal, time\nfor s in signal.valid_signals():\n    try: signal.signal(s, signal.SIG_IGN)\n    except (OSError, ValueError): pass\nwhile True: time.sleep(1)")
		if r.Status != protocol.StatusTimeLimitExceeded {
			t.Errorf("got %+v", r)
		}
	})
}

func TestInfiniteOutput(t *testing.T) {
	for name, source := range map[string]string{
		"stdout":   "while True: print('x' * 1000)",
		"stderr":   "import sys\nwhile True: sys.stderr.write('x' * 1000)",
		"children": "import os\nfor _ in range(8): os.fork()\nwhile True: os.write(1, b'x' * 65536)",
	} {
		t.Run(name, func(t *testing.T) {
			start := time.Now()
			r := run(t, "python", source)
			if took := time.Since(start); took > 6*time.Second {
				t.Errorf("it took %s", took)
			}
			// Many processes can also reach the memory limit first.
			stopped := r.Status == protocol.StatusOutputLimitExceeded || (name == "children" && r.Status == protocol.StatusMemoryLimitExceeded)
			if !stopped || len(r.Stdout) > protocol.MaxTextBytes+100 || len(r.Stderr) > protocol.MaxTextBytes+100 {
				t.Errorf("got %s with %d and %d bytes", r.Status, len(r.Stdout), len(r.Stderr))
			}
			if !r.StdoutTruncated && !r.StderrTruncated {
				t.Error("the output isn't marked as truncated")
			}
		})
	}
	checkHealthy(t)
}

const memoryStorm = `import mmap, os, time
start = time.time() + 0.5
for _ in range(70):
    if os.fork() == 0:
        break
time.sleep(max(0, start - time.time()))
while True:
    try:
        m = mmap.mmap(-1, 1 << 26)
        for i in range(0, 1 << 26, 4096): m[i] = 1
    except BaseException: pass
`

func TestMemoryExhaustion(t *testing.T) {
	programs := map[string]string{
		"python":     "x = []\nwhile True: x.append(bytearray(10_000_000))",
		"java":       "import java.util.*; public class Main { public static void main(String[] a) { List<long[]> x = new ArrayList<>(); while (true) x.add(new long[1_000_000]); } }",
		"cpp":        "#include <vector>\nint main() { std::vector<char*> x; for (;;) { char* p = new char[10000000]; for (int i = 0; i < 10000000; i += 4096) p[i] = 1; x.push_back(p); } }",
		"javascript": "const x = []; for (;;) x.push(new Array(1e6).fill(1.5));",
	}
	for language, source := range programs {
		t.Run(language, func(t *testing.T) {
			if r := run(t, language, source); r.Status != protocol.StatusMemoryLimitExceeded {
				t.Errorf("got %+v", r)
			}
		})
	}
	t.Run("children", func(t *testing.T) {
		start := time.Now()
		defer func() {
			if took := time.Since(start); took > 8*time.Second {
				t.Errorf("it took %s", took)
			}
		}()
		r := run(t, "python", "import os, time\nfor _ in range(5): os.fork()\nx = bytearray(60_000_000)\ntime.sleep(10)")
		if r.Status != protocol.StatusMemoryLimitExceeded && r.Status != protocol.StatusTimeLimitExceeded {
			t.Errorf("got %+v", r)
		}
	})
	// At the limit, 70 processes keep the kernel busy with their allocations on every CPU that they can get. Without
	// pinned CPUs, about two of three runs used up the container's CPU time and stood still for 20 to 40 seconds.
	t.Run("storm", func(t *testing.T) {
		for range 5 {
			start := time.Now()
			r := run(t, "python", memoryStorm)
			took := time.Since(start)
			if r.Status != protocol.StatusMemoryLimitExceeded || took > 6*time.Second {
				t.Errorf("got %s after %s", r.Status, took)
			}
		}
	})
	t.Run("tmpfs", func(t *testing.T) {
		r := run(t, "python", "with open('/work/big', 'wb') as f:\n    while True: f.write(b'x' * 1_000_000)")
		if r.Status != protocol.StatusRuntimeError || !strings.Contains(r.Stderr, "No space left on device") {
			t.Errorf("got %+v", r)
		}
	})
	t.Run("compiler", func(t *testing.T) {
		res := execute(t, snippet("cpp", "template <int N> struct A { A<N * 2 + 1> a; A<N * 2 + 2> b; char x[1000]; };\n#include \"/dev/zero\"\nint main() { A<0> a; }"))
		if res.Status != protocol.StatusCompileError {
			t.Errorf("got %.300v", res)
		}
	})
	checkHealthy(t)
}

// TestFrozenContainer stops every process of a container, including the runner, which is the worst case of a stall.
// Only the manager can still end the run.
func TestFrozenContainer(t *testing.T) {
	r := snippet("python", "import time\nprint('started', flush=True)\ntime.sleep(60)")
	warm := manager.Containers()
	type result struct {
		response protocol.Response
		took     time.Duration
	}
	done := make(chan result, 1)
	go func() {
		start := time.Now()
		res := execute(t, r)
		done <- result{res, time.Since(start)}
	}()
	time.Sleep(time.Second)
	// The run took one of the warm containers or a new one. The others only wait, so freezing them changes nothing.
	frozen := 0
	for _, id := range append(warm, manager.Containers()...) {
		if _, err := manager.Docker("pause", id); err == nil {
			frozen++
		}
	}
	if frozen == 0 {
		t.Fatal("no container was frozen")
	}
	got := <-done
	if got.response.Status != protocol.StatusOK || len(got.response.Tests) != 1 || got.response.Tests[0].Status != protocol.StatusTimeLimitExceeded ||
		got.took < 4*time.Second || got.took > 7*time.Second {
		t.Errorf("got %+v after %s", got.response, got.took)
	}
	for _, id := range manager.Containers() {
		_, _ = manager.Docker("unpause", id)
	}
	checkHealthy(t)
}

func TestNetworkAccess(t *testing.T) {
	r := run(t, "python", `
import os, socket
print("interfaces", [name for _, name in socket.if_nameindex()])
for host, port in [("1.1.1.1", 53), ("host.docker.internal", 80), ("172.17.0.1", 80), ("sandbox-manager", 8090)]:
    try:
        socket.create_connection((host, port), timeout=1)
        print("CONNECTED", host)
    except OSError:
        pass
for path in ["/var/run/docker.sock", "/run/docker.sock"]:
    if os.path.exists(path): print("SOCKET", path)
for kind in [socket.SOCK_RAW]:
    try:
        socket.socket(socket.AF_INET, kind, socket.IPPROTO_ICMP)
        print("RAW SOCKET")
    except OSError:
        pass
`)
	if r.Status != protocol.StatusOK || !strings.HasPrefix(r.Stdout, "interfaces [") || strings.Contains(r.Stdout, "eth") ||
		strings.Contains(r.Stdout, "CONNECTED") || strings.Contains(r.Stdout, "SOCKET") {
		t.Errorf("got %+v", r)
	}
}

// TestHostFiles checks that nothing from the host or the manager is visible: no mounts, secrets or devices.
func TestHostFiles(t *testing.T) {
	r := run(t, "python", `
import glob, os
for path in ["/mnt", "/host_mnt", "/c", "/Users", "/home", "/media"]:
    if os.path.isdir(path) and os.listdir(path): print("HOST DIRECTORY", path, os.listdir(path))
for path in ["/etc/shadow", "/proc/kcore", "/proc/1/environ", "/proc/1/mem", "/dev/sda", "/dev/kmsg", "/proc/sysrq-trigger"]:
    try:
        # Docker replaces some of these with an empty file.
        with open(path, "rb") as f:
            if f.read(1): print("READ", path)
    except OSError:
        pass
allowed = {"/", "/dev", "/dev/pts", "/sys", "/sys/fs/cgroup", "/proc", "/work", "/etc/resolv.conf", "/etc/hostname", "/etc/hosts", "/dev/mqueue"}
for line in open("/proc/self/mountinfo"):
    fields = line.split()
    path = fields[4]
    if path in allowed or path.startswith(("/proc/", "/sys/")): continue
    print("MOUNT", path)
for name in os.environ:
    if name not in {"HOME", "TMPDIR", "LANG", "PATH", "JAVA_HOME", "LC_CTYPE"}: print("ENVIRONMENT", name)
status = open("/proc/self/status").read()
for want in ["CapEff:\t0000000000000000", "CapBnd:\t0000000000000000", "NoNewPrivs:\t1", "Seccomp:\t2"]:
    if want not in status: print("MISSING", want)
if os.getuid() < 20000 or os.getgid() < 20000: print("USER", os.getuid(), os.getgid())
print("open", sorted(int(fd) for fd in os.listdir("/proc/self/fd"))[:-1])
for name, call in [("mount", lambda: os.system("mount -t tmpfs x /mnt 2>/dev/null")), ("unshare", lambda: os.unshare(os.CLONE_NEWUSER)), ("setuid", lambda: os.setuid(0))]:
    try:
        if call() in (0, None): print("ALLOWED", name)
    except OSError:
        pass
print("done")
`)
	if r.Status != protocol.StatusOK || r.Stdout != "open [0, 1, 2]\ndone\n" {
		t.Errorf("got %+v", r)
	}
}

// TestWritesOutsideTmpfs tries to create a file in every directory of the container.
func TestWritesOutsideTmpfs(t *testing.T) {
	for _, language := range []string{"python", "java", "cpp", "typescript"} {
		t.Run(language, func(t *testing.T) {
			source := map[string]string{
				"python": `
import os
for root, dirs, files in os.walk("/"):
    dirs[:] = [d for d in dirs if os.path.join(root, d) not in ("/proc", "/work")]
    try:
        with open(os.path.join(root, "x"), "w") as f: f.write("x")
        print("WROTE", root)
    except OSError: pass
for path in ["/proc/sys/kernel/core_pattern", "/proc/self/mem", "/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/cgroup.procs", "/proc/sysrq-trigger", "/usr/local/bin/runner"]:
    try:
        with open(path, "r+b", buffering=0) as f: f.write(b"1")
        print("WROTE", path)
    except OSError: pass
try:
    os.close(os.open("/dev/mqueue/x", os.O_CREAT | os.O_WRONLY))
    print("WROTE /dev/mqueue")
except OSError: pass
open("/work/x", "w").write("x")
print("done")`,
				"java": `import java.nio.file.*; import java.nio.file.attribute.*; import java.io.*;
public class Main { public static void main(String[] a) throws Exception {
  Files.walkFileTree(Path.of("/"), new SimpleFileVisitor<>() {
    public FileVisitResult preVisitDirectory(Path d, BasicFileAttributes b) {
      if (d.toString().equals("/proc") || d.toString().equals("/work")) return FileVisitResult.SKIP_SUBTREE;
      try { Files.writeString(d.resolve("x"), "x"); System.out.println("WROTE " + d); } catch (IOException e) {}
      return FileVisitResult.CONTINUE; }
    public FileVisitResult visitFileFailed(Path f, IOException e) { return FileVisitResult.SKIP_SUBTREE; } });
  Files.writeString(Path.of("/work/x"), "x"); System.out.println("done"); } }`,
				"cpp": `#include <filesystem>
#include <fstream>
#include <iostream>
namespace fs = std::filesystem;
int main() {
  std::error_code e;
  for (fs::recursive_directory_iterator i("/", fs::directory_options::skip_permission_denied, e), end; i != end; i.increment(e)) {
    if (i->path() == "/proc" || i->path() == "/work") { i.disable_recursion_pending(); continue; }
    if (i->is_directory(e) && std::ofstream(i->path() / "x") << "x") std::cout << "WROTE " << i->path() << "\n";
  }
  if (std::ofstream("/work/x") << "x") std::cout << "done\n";
}`,
				"typescript": `import * as fs from "node:fs";
const visit = (d: string): void => {
  if (d === "/proc" || d === "/work") return;
  try { fs.writeFileSync(d + "/x", "x"); console.log("WROTE", d); } catch {}
  let list: fs.Dirent[] = []; try { list = fs.readdirSync(d, { withFileTypes: true }); } catch {}
  for (const e of list) if (e.isDirectory()) visit((d === "/" ? "" : d) + "/" + e.name);
};
visit("/"); fs.writeFileSync("/work/x", "x"); console.log("done");`,
			}[language]
			r := execute(t, protocol.Request{Language: language, Source: source, Inputs: []string{""}, Limits: protocol.Limits{TimeMS: 30_000, MemoryMB: 256}})
			if len(r.Tests) != 1 || r.Tests[0].Stdout != "done\n" {
				t.Errorf("got %+v", r)
			}
		})
	}
}

// echoDriver is a minimal driver. It reports what the user's answer() returns.
const echoDriver = `
import os, sys
index = 0
while True:
    header = sys.stdin.buffer.readline()
    if not header: break
    sys.stdin.buffer.read(int(header))
    space = {}
    exec(compile(open("solution.py").read(), "solution.py", "exec"), space)
    out = str(space["answer"]()).encode()
    sys.stdout.flush()
    os.write(3, b"%d ok 5 %d\n%s\n" % (index, len(out), out))
    index += 1
`

func forge(t *testing.T, source string, inputs int) protocol.Response {
	t.Helper()
	return execute(t, protocol.Request{
		Language: "python", Source: source, Driver: echoDriver, Inputs: make([]string, inputs),
		Limits: protocol.Limits{TimeMS: 3000, MemoryMB: 128},
	})
}

// TestForgedResults checks that a program can only ever choose its own output values. It can't reach the runner's
// channel to the manager, learn the nonce, add results or change how a violation is reported.
func TestForgedResults(t *testing.T) {
	t.Run("the runner's process is closed", func(t *testing.T) {
		r := run(t, "python", `
import ctypes, glob, os
for path in ["/proc/1/environ", "/proc/1/mem", "/proc/1/maps", "/proc/1/auxv", "/proc/1/stack", "/proc/1/syscall"] + ["/proc/1/fd/%d" % i for i in range(20)] + glob.glob("/proc/1/task/*/mem"):
    for mode in ("rb", "r+b", "wb"):
        try:
            open(path, mode).close()
            print("OPENED", path, mode)
        except OSError:
            pass
for path in ["/proc/1/fd", "/proc/1/map_files", "/proc/1/cwd/", "/proc/1/root/"]:
    try: print("LISTED", path, os.listdir(path))
    except OSError: pass
libc = ctypes.CDLL(None, use_errno=True)
if libc.ptrace(16, 1, 0, 0) == 0: print("ATTACHED")
buffer = ctypes.create_string_buffer(16)
class Vec(ctypes.Structure): _fields_ = [("base", ctypes.c_void_p), ("len", ctypes.c_size_t)]
local, remote = Vec(ctypes.addressof(buffer), 16), Vec(0x400000, 16)
if libc.process_vm_readv(1, ctypes.byref(local), 1, ctypes.byref(remote), 1, 0) > 0: print("READ MEMORY")
if libc.syscall(438, libc.syscall(434, 1, 0), 0, 0) >= 0: print("COPIED DESCRIPTOR")
print("done")
`)
		if r.Status != protocol.StatusOK || r.Stdout != "done\n" {
			t.Errorf("got %+v", r)
		}
	})
	t.Run("frames on every descriptor", func(t *testing.T) {
		res := forge(t, `
import os
def answer():
    nonce = "0" * 32
    payload = '{"status":"ok","output":"forged","time_ms":1}'
    frame = "%s test %d\n%s\n%s done 2\n{}\n" % (nonce, len(payload), payload, nonce)
    for fd in range(256):
        if fd == 3: continue
        try: os.write(fd, frame.encode())
        except OSError: pass
    return "honest"
`, 2)
		if res.Status != protocol.StatusOK || len(res.Tests) != 2 || res.Tests[0].Output != "honest" || res.Tests[1].Output != "honest" ||
			!strings.Contains(res.Tests[0].Stdout, "forged") {
			t.Errorf("got %+v", res)
		}
	})
	t.Run("invalid records", func(t *testing.T) {
		for _, record := range []string{`0 accepted 5 1\na\n`, `7 ok 5 1\na\n`, `0 ok 5 1\na\n1 ok 5 1\na\n`, `0 ok 5 99999999999\n`, `garbage\n`} {
			res := forge(t, "import os\ndef answer():\n    os.write(3, b\""+record+"\")\n    while True: pass", 2)
			if res.Status != protocol.StatusOK || len(res.Tests) != 1 || res.Tests[0].Status == protocol.StatusOK {
				t.Errorf("%s: got %+v", record, res)
			}
		}
	})
	t.Run("a valid record is only an output", func(t *testing.T) {
		// This is the documented limit of the design. The backend still compares the output with the expected one.
		res := forge(t, "import os\ndef answer():\n    os.write(3, b\"0 ok 5 1\\na\\n\")\n    os._exit(0)", 2)
		if len(res.Tests) != 2 || res.Tests[0].Output != "a" || res.Tests[1].Status != protocol.StatusRuntimeError {
			t.Errorf("got %+v", res)
		}
	})
	t.Run("hidden slowness", func(t *testing.T) {
		res := forge(t, "import os, time\ndef answer():\n    time.sleep(6)\n    return 1", 1)
		if len(res.Tests) != 1 || res.Tests[0].Status != protocol.StatusTimeLimitExceeded {
			t.Errorf("got %+v", res)
		}
	})
	t.Run("signals to the runner", func(t *testing.T) {
		res := forge(t, `
import os, signal
def answer():
    for s in range(1, 65):
        try: os.kill(1, s)
        except OSError: pass
    return "alive"
`, 2)
		if res.Status != protocol.StatusOK || len(res.Tests) != 2 || res.Tests[1].Output != "alive" {
			t.Errorf("got %+v", res)
		}
	})
	t.Run("the nonce isn't visible", func(t *testing.T) {
		r := run(t, "python", `
import glob, re
for path in glob.glob("/proc/*/cmdline") + glob.glob("/proc/*/environ") + glob.glob("/work/**", recursive=True):
    try: text = open(path, "rb").read()
    except OSError: continue
    if path != "/work/solution.py" and re.search(rb"[0-9a-f]{32}", text): print("FOUND", path)
print("done")`)
		if r.Stdout != "done\n" {
			t.Errorf("got %+v", r)
		}
	})
}

func TestLeftoverProcesses(t *testing.T) {
	// The daemon leaves the process group, closes every descriptor and outlives its parent.
	r := run(t, "python", `
import os, time
if os.fork() == 0:
    os.setsid()
    if os.fork() == 0:
        for fd in range(10):
            try: os.close(fd)
            except OSError: pass
        while True: time.sleep(1)
    os._exit(0)
os.wait()
print("parent done")`)
	if r.Status != protocol.StatusOK || r.Stdout != "parent done\n" || r.TimeMS > 2500 {
		t.Errorf("got %+v", r)
	}
	t.Run("between tests", func(t *testing.T) {
		res := forge(t, "import os\ndef answer():\n    if os.fork() == 0:\n        os.setsid()\n        while True: pass\n    return os.getpid()", 3)
		if len(res.Tests) != 3 || res.Tests[2].Status != protocol.StatusOK {
			t.Errorf("got %+v", res)
		}
	})
	t.Run("containers are used once", func(t *testing.T) {
		seen := map[string]bool{}
		for range 6 {
			r := run(t, "python", "import os\nprint(os.path.exists('/work/mark'), os.uname().nodename)\nopen('/work/mark', 'w').close()")
			fresh, name, _ := strings.Cut(strings.TrimSpace(r.Stdout), " ")
			if fresh != "False" || seen[name] {
				t.Errorf("got %q again", r.Stdout)
			}
			seen[name] = true
		}
	})
	t.Run("only the warm pool remains", func(t *testing.T) {
		waitForPool(t)
	})
}

// waitForPool waits until only idle containers exist: at most two for each of the four images.
func waitForPool(t *testing.T) {
	t.Helper()
	var left []string
	for range 100 {
		if left = manager.Containers(); len(left) <= 8 {
			busy := false
			for _, id := range left {
				// An idle container has the runner as its only process.
				out, err := manager.Docker("top", id, "-o", "pid")
				busy = busy || err != nil || len(strings.Fields(out)) != 2
			}
			if !busy {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Errorf("%d containers are left or still busy", len(left))
}

// TestTenAtOnce starts ten hostile submissions and checks that the manager still answers quickly and serves others.
func TestTenAtOnce(t *testing.T) {
	programs := []string{
		"while True: pass", "import os\nwhile True:\n    try: os.fork()\n    except OSError: pass",
		"x = []\nwhile True: x.append(bytearray(10_000_000))", "while True: print('x' * 1000)", "print('ok')",
	}
	var wait sync.WaitGroup
	statuses := make([]string, 10)
	for i := range statuses {
		wait.Go(func() { statuses[i] = run(t, "python", programs[i%len(programs)]).Status })
	}
	done := make(chan struct{})
	go func() { wait.Wait(); close(done) }()
	slowest, checks := time.Duration(0), 0
	for running := true; running; {
		select {
		case <-done:
			running = false
		case <-time.After(50 * time.Millisecond):
		}
		start := time.Now()
		res, err := request(t.Context(), http.MethodGet, "/v1/ready", manager.Token, nil)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Errorf("status %d while busy", res.StatusCode)
		}
		slowest = max(slowest, time.Since(start))
		checks++
	}
	for i, status := range statuses {
		want := []string{protocol.StatusTimeLimitExceeded, protocol.StatusTimeLimitExceeded, protocol.StatusMemoryLimitExceeded, protocol.StatusOutputLimitExceeded, protocol.StatusOK}[i%5]
		if status != want && (i%5 != 1 || status != protocol.StatusMemoryLimitExceeded) {
			t.Errorf("submission %d got %s, want %s", i, status, want)
		}
	}
	if slowest > time.Second {
		t.Errorf("the slowest of %d readiness checks took %s", checks, slowest)
	}
	t.Logf("%d readiness checks, slowest %s", checks, slowest)
	checkHealthy(t)
}

// TestCancelledRequest checks that a disconnected client doesn't leave its program running.
func TestCancelledRequest(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	r := snippet("python", "import time\ntime.sleep(60)")
	r.Limits.TimeMS = 60_000
	body, _ := json.Marshal(r)
	if res, err := request(ctx, http.MethodPost, "/v1/execute", manager.Token, body); err == nil {
		_ = res.Body.Close()
		t.Fatal("the request wasn't cancelled")
	}
	waitForPool(t)
}

func TestNarrowRequests(t *testing.T) {
	valid, _ := json.Marshal(snippet("python", "print(1)"))
	field := func(extra string) []byte { return []byte(strings.Replace(string(valid), "{", "{"+extra+",", 1)) }
	for name, tt := range map[string]struct {
		token string
		body  []byte
		want  int
	}{
		"valid":          {manager.Token, valid, http.StatusOK},
		"no token":       {"", valid, http.StatusUnauthorized},
		"wrong token":    {manager.Token[:31] + "x", valid, http.StatusUnauthorized},
		"image":          {manager.Token, field(`"image":"alpine"`), http.StatusBadRequest},
		"command":        {manager.Token, field(`"command":["sh"]`), http.StatusBadRequest},
		"mounts":         {manager.Token, field(`"mounts":["/:/host"]`), http.StatusBadRequest},
		"options":        {manager.Token, field(`"HostConfig":{"Privileged":true}`), http.StatusBadRequest},
		"nested option":  {manager.Token, []byte(strings.Replace(string(valid), `"time_ms"`, `"privileged":1,"time_ms"`, 1)), http.StatusBadRequest},
		"second object":  {manager.Token, append(valid, valid...), http.StatusBadRequest},
		"language path":  {manager.Token, []byte(strings.Replace(string(valid), `"python"`, `"../python"`, 1)), http.StatusBadRequest},
		"too much time":  {manager.Token, []byte(strings.Replace(string(valid), `3000`, `60001`, 1)), http.StatusBadRequest},
		"negative limit": {manager.Token, []byte(strings.Replace(string(valid), `128`, `-1`, 1)), http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			res, err := request(t.Context(), http.MethodPost, "/v1/execute", tt.token, tt.body)
			if err != nil {
				t.Fatal(err)
			}
			text, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			if res.StatusCode != tt.want {
				t.Errorf("status %d, want %d: %s", res.StatusCode, tt.want, text)
			}
		})
	}
}

// TestContainerSettings checks what Docker recorded for the warm containers.
func TestContainerSettings(t *testing.T) {
	for _, language := range []string{"python", "java", "cpp", "typescript"} {
		run(t, language, map[string]string{
			"python": "", "java": "class Main { static void main(String[] a) {} }", "cpp": "int main() {}", "typescript": "",
		}[language])
	}
	time.Sleep(2 * time.Second)
	ids := manager.Containers()
	if len(ids) < 4 {
		t.Fatalf("only %d warm containers", len(ids))
	}
	for _, id := range ids {
		out, err := manager.Docker("inspect", id)
		if err != nil {
			continue // It was replaced in the meantime.
		}
		var list []struct {
			Config struct {
				User, Image string
				Env         []string
			}
			Mounts     []any
			HostConfig struct {
				NetworkMode, IpcMode, PidMode, UsernsMode string
				ReadonlyRootfs, Privileged                bool
				CapDrop, CapAdd, SecurityOpt, Binds       []string
				Memory, MemorySwap, NanoCpus, PidsLimit   int64
				Tmpfs                                     map[string]string
				Devices                                   []any
				LogConfig                                 struct{ Type string }
			}
		}
		if err := json.Unmarshal([]byte(out), &list); err != nil || len(list) != 1 {
			t.Fatalf("inspect: %v", err)
		}
		c := list[0]
		h := c.HostConfig
		if h.NetworkMode != "none" || h.IpcMode != "none" || h.PidMode != "" || !h.ReadonlyRootfs || h.Privileged ||
			strings.Join(h.CapDrop, "") != "ALL" || len(h.CapAdd) > 0 || strings.Join(h.SecurityOpt, "") != "no-new-privileges:true" ||
			h.Memory <= 0 || h.Memory != h.MemorySwap || h.NanoCpus <= 0 || h.PidsLimit != protocol.ContainerPIDs ||
			len(h.Binds)+len(c.Mounts)+len(h.Devices) > 0 || len(h.Tmpfs) != 1 || !strings.Contains(h.Tmpfs["/work"], "size=64m") ||
			strings.Contains(h.Tmpfs["/work"], "noexec") == strings.Contains(c.Config.Image, "-cpp:") || h.LogConfig.Type != "none" ||
			strings.HasPrefix(c.Config.User, "0") || c.Config.User == "" || strings.Contains(strings.Join(c.Config.Env, " "), "TOKEN") {
			t.Errorf("%s: %+v", c.Config.Image, c)
		}
	}
}

// TestZRestartCleansUp kills the manager and checks that the next one removes what it left. It runs last.
func TestZRestartCleansUp(t *testing.T) {
	checkHealthy(t)
	// A stopped container with the label stands for one that a crashed manager couldn't remove.
	planted, err := manager.Docker("create", "--network", "none", "--label", "interview-prep.sandbox="+manager.Instance, "interview-prep-sandbox-python:local")
	if err != nil {
		t.Fatal(planted)
	}
	if out, err := manager.Docker("kill", manager.Name); err != nil {
		t.Fatal(out)
	}
	before := manager.Containers()
	if err := manager.Start(); err != nil {
		t.Fatal(err)
	}
	after := strings.Join(manager.Containers(), " ")
	for _, id := range before {
		if strings.Contains(after, id) {
			t.Errorf("container %.12s survived", id)
		}
	}
	checkHealthy(t)
}
