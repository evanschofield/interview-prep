// Command runner is PID 1 in every sandbox container. It compiles one submission, runs it against each input and
// reports the results to sandbox-manager. docs/reference/driver-protocol.md is the specification.
package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/evanschofield/interview-prep/sandbox/protocol"
)

const workDir = "/work"

// plan says how to build and start a program. Paths are relative to workDir.
type plan struct {
	files   map[string]string
	compile []string
	run     []string
}

// publicType finds the public top-level type, because javac needs the file to have the same name.
// A nested static type doesn't match, and a match on any other nested type is harmless.
var publicType = regexp.MustCompile(`(?m)^\s*public\s+(?:(?:final|abstract|sealed|strictfp)\s+)*(?:class|interface|enum|record)\s+([A-Za-z_$][\w$]*)`)

func newPlan(h protocol.Header) (plan, error) {
	snippet := h.Driver == ""
	p := plan{files: map[string]string{}}
	add := func(name, text string) {
		if text != "" {
			p.files[name] = text
		}
	}
	switch h.Language {
	case "python":
		p.files["solution.py"] = h.Source
		add("driver.py", h.Driver)
		p.compile = []string{"python3", "-I", "-S", "/opt/sandbox/check.py", "solution.py"}
		p.run = []string{"python3", "-I", "-B", "-X", "utf8", pick(snippet, "solution.py", "driver.py")}
	case "java":
		p.java(h, snippet)
	case "cpp":
		p.files["solution.cpp"] = h.Source
		add("driver.cpp", h.Driver)
		// The flags must match those that built the precompiled header.
		p.compile = []string{"g++", "-std=c++23", "-O2", "-g1", "-D_GLIBCXX_ASSERTIONS", "-w", "-fmax-errors=20",
			"-fdiagnostics-color=never", "-fno-diagnostics-show-caret", "-o", "program"}
		if snippet {
			p.compile = append(p.compile, "solution.cpp")
		} else {
			p.compile = append(p.compile, "-include", "/opt/sandbox/prelude.hpp", "driver.cpp", "-lstdc++exp")
		}
		p.run = []string{"./program"}
	case "javascript":
		p.files["solution.js"] = h.Source
		if !snippet {
			p.files["driver.js"] = h.Driver
			p.files["package.json"] = `{"type":"module"}`
		}
		p.compile = []string{"node", "--check", "solution.js"}
		p.run = append(node(h.Limits.MemoryMB), pick(snippet, "solution.js", "driver.js"))
	case "typescript":
		p.files["solution.ts"] = h.Source
		add("driver.ts", h.Driver)
		p.files["package.json"] = `{"type":"module"}`
		p.compile = []string{"tsc", "--ignoreConfig", "--strict", "--target", "esnext", "--lib", "esnext", "--module", "nodenext",
			"--moduleDetection", "force", "--typeRoots", "/opt/sandbox/node_modules/@types", "--types", "node", "--skipLibCheck",
			"--sourceMap", "--noEmitOnError", "--pretty", "false", "--outDir", "out", "solution.ts"}
		if !snippet {
			p.compile = append(p.compile, "driver.ts")
		}
		p.run = append(node(h.Limits.MemoryMB), "--enable-source-maps", pick(snippet, "out/solution.js", "out/driver.js"))
	default:
		return p, fmt.Errorf("unknown language %q", h.Language)
	}
	return p, nil
}

func (p *plan) java(h protocol.Header, snippet bool) {
	name := "Solution"
	if m := publicType.FindStringSubmatch(h.Source); m != nil {
		name = m[1]
	} else if snippet {
		name = "Main"
	}
	main := name
	// These JVM flags must match those that built the ahead-of-time cache.
	p.compile = []string{"javac", "-J-XX:AOTCache=/opt/sandbox/javac.aot", "-J-XX:+UseSerialGC", "-J-XX:TieredStopAtLevel=1",
		"-J-XX:-UsePerfData", "-J-Xmx512m", "-encoding", "UTF-8", "-Xlint:none", "-nowarn", "-g", "-proc:none", "-d", "out"}
	if snippet {
		p.files[name+".java"] = h.Source
	} else {
		main = "Driver__"
		p.files[name+".java"] = protocol.JavaPreamble + h.Source
		p.files["Driver__.java"] = h.Driver
		p.compile = append(p.compile, "Driver__.java")
	}
	p.compile = append(p.compile, name+".java")
	p.run = []string{"java", fmt.Sprintf("-Xmx%dm", h.Limits.MemoryMB), "-XX:+UseSerialGC", "-XX:-UsePerfData", "-XX:-OmitStackTraceInFastThrow",
		"-XX:MaxMetaspaceSize=64m", "-XX:ReservedCodeCacheSize=48m", "-XX:ErrorFile=/dev/null", "-Djava.io.tmpdir=/work/tmp",
		"-Dstdout.encoding=UTF-8", "-Dstderr.encoding=UTF-8", "-cp", "out", main}
}

// node returns the interpreter with a deep stack, which stays below the 64 MiB that the launcher allows.
func node(memoryMB int) []string {
	return []string{"node", fmt.Sprintf("--max-old-space-size=%d", memoryMB), "--stack-size=60000", "--require=/opt/sandbox/stdio.cjs"}
}

func pick(condition bool, yes, no string) string {
	if condition {
		return yes
	}
	return no
}

// cleanPaths reduces paths in compiler and program output to the file name.
func cleanPaths(s string) string {
	return strings.NewReplacer("file://"+workDir+"/out/", "", "file://"+workDir+"/", "", workDir+"/out/", "", workDir+"/", "").Replace(s)
}
