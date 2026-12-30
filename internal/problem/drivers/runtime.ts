// Generated test driver. Reads inputs from fd 0 and writes one record per test to fd 3.
import { readSync, writeSync } from "node:fs";

const now = process.hrtime.bigint;
const MAX_NODES = 2_000_000;

class Mismatch extends Error {}

class Reader {
  data: any;
  pos: any;
  constructor(data: any) {
    this.data = data;
    this.pos = 0;
  }
  token(): any {
    const start = this.pos;
    let end = this.data.indexOf(32, start);
    if (end < 0) end = this.data.length;
    this.pos = end + 1;
    return this.data.latin1Slice(start, end);
  }
  integer(): any {
    const data = this.data;
    let i = this.pos;
    const negative = data[i] === 45;
    if (negative) i++;
    let value = 0;
    for (; i < data.length && data[i] !== 32; i++) value = value * 10 + data[i] - 48;
    this.pos = i + 1;
    return negative && value !== 0 ? -value : value;
  }
  string(): any {
    const colon = this.data.indexOf(58, this.pos);
    const start = colon + 1;
    const end = start + Number(this.data.latin1Slice(this.pos, colon));
    this.pos = end + 1;
    return this.data.utf8Slice(start, end);
  }
}

function decode(t: any, r: any): any {
  switch (t[0]) {
    case "int":
      return r.integer();
    case "long":
      return BigInt(r.token());
    case "float":
      return Number(r.token());
    case "bool":
      return r.token() === "1";
    case "string":
      return r.string();
    case "nullable":
      return r.token() === "1" ? decode(t[1], r) : null;
    case "list":
    case "graph": {
      const n = r.integer();
      const item: any = t[0] === "graph" ? ["list", ["int"]] : t[1];
      const out: any = [];
      for (let i = 0; i < n; i++) out.push(decode(item, r));
      return out;
    }
    case "map": {
      const n = r.integer();
      const out: any = new Map();
      for (let i = 0; i < n; i++) {
        const key = decode(t[1], r);
        out.set(key, decode(t[2], r));
      }
      return out;
    }
    case "linked_list": {
      const nodes: any = decode(["list", ["int"]], r).map((v: any) => new Nodes.ListNode(v));
      for (let i = 1; i < nodes.length; i++) nodes[i - 1].next = nodes[i];
      return nodes[0] ?? null;
    }
    default: {
      const values: any = decode(["list", ["nullable", ["int"]]], r);
      if (values.length === 0) return null;
      const level: any = [new Nodes.TreeNode(values[0])];
      let i = 1;
      for (let k = 0; i < values.length; k++) {
        for (const side of ["left", "right"]) {
          if (i < values.length && values[i] !== null) level.push((level[k][side] = new Nodes.TreeNode(values[i])));
          i++;
        }
      }
      return level[0];
    }
  }
}

function typeName(t: any): any {
  switch (t[0]) {
    case "int":
    case "float":
      return "number";
    case "long":
      return "bigint";
    case "bool":
      return "boolean";
    case "list":
      return t[1][0] === "nullable" ? `(${typeName(t[1])})[]` : `${typeName(t[1])}[]`;
    case "graph":
      return "number[][]";
    case "map":
      return `Map<${typeName(t[1])}, ${typeName(t[2])}>`;
    case "nullable":
      return `${typeName(t[1])} | null`;
    case "linked_list":
      return "ListNode | null";
    case "binary_tree":
      return "TreeNode | null";
    default:
      return t[0];
  }
}

function mismatch(t: any, v: any): any {
  const got = v === null || v === undefined ? String(v) : typeof v === "object" ? (v.constructor?.name ?? "object") : typeof v;
  throw new Mismatch(`Expected a return value of type ${typeName(t)}, but got ${got}.`);
}

function encode(t: any, v: any, out: any): any {
  switch (t[0]) {
    case "int":
    case "long":
    case "float":
      if (typeof v !== "number" && typeof v !== "bigint") mismatch(t, v);
      if (v !== v) out.push("nan");
      else if (v === Infinity) out.push("inf");
      else if (v === -Infinity) out.push("-inf");
      else out.push(t[0] === "float" && Object.is(v, -0) ? "-0" : String(v));
      return;
    case "bool":
      if (typeof v !== "boolean") mismatch(t, v);
      out.push(v ? "1" : "0");
      return;
    case "string": {
      if (typeof v !== "string") mismatch(t, v);
      const text = v.toWellFormed();
      out.push(`${Buffer.byteLength(text)}:${text}`);
      return;
    }
    case "nullable":
      if (v === null || v === undefined) {
        out.push("0");
        return;
      }
      out.push("1");
      encode(t[1], v, out);
      return;
    case "list":
    case "graph": {
      if (!Array.isArray(v)) mismatch(t, v);
      const item: any = t[0] === "graph" ? ["list", ["int"]] : t[1];
      out.push(String(v.length));
      for (let i = 0; i < v.length; i++) encode(item, v[i], out);
      return;
    }
    case "map":
      if (!(v instanceof Map)) mismatch(t, v);
      out.push(String(v.size));
      for (const [key, value] of v) {
        encode(t[1], key, out);
        encode(t[2], value, out);
      }
      return;
    case "linked_list": {
      const items: any = [];
      for (let node: any = v ?? null; node !== null && node !== undefined; node = node.next) {
        if (typeof node !== "object" || !("val" in node)) mismatch(t, node);
        if (items.length >= MAX_NODES) throw new Mismatch("The returned linked list has a cycle or is too long.");
        items.push(node.val);
      }
      encode(["list", ["int"]], items, out);
      return;
    }
    default: {
      const values: any = [];
      const level: any = [v ?? null];
      for (let i = 0; i < level.length; i++) {
        const node = level[i];
        if (node === null || node === undefined) {
          values.push(null);
          continue;
        }
        if (typeof node !== "object" || !("val" in node)) mismatch(t, node);
        if (level.length > 2 * MAX_NODES) throw new Mismatch("The returned tree has a cycle or is too large.");
        values.push(node.val);
        level.push(node.left, node.right);
      }
      while (values.length > 0 && values[values.length - 1] === null) values.pop();
      encode(["list", ["nullable", ["int"]]], values, out);
    }
  }
}

function writeAll(fd: any, data: any): any {
  for (let done = 0; done < data.length; ) {
    try {
      done += writeSync(fd, data, done);
    } catch (e: any) {
      if (e.code !== "EAGAIN") throw e;
    }
  }
}

// Writes the error to stderr as a block that the backend can parse, with frames from the user's file only.
function report(error: any): any {
  let message: any = "";
  let line: any = 0;
  const frames: any = [];
  try {
    const isError = error instanceof Error;
    message = error instanceof Mismatch ? error.message : isError ? `${error.name}: ${error.message}` : `Uncaught ${String(error)}`;
    for (const text of String(isError ? error.stack : "").split("\n")) {
      const at: any = /^\s*at (?:(.*?) \()?.*solution\.[jt]s:(\d+):\d+\)?$/.exec(text);
      if (!at) continue;
      line ||= Number(at[2]);
      frames.push(`at ${(at[1] ?? "top level").replace(/^(async )?(Module|Object)\./, "")} (line ${at[2]})`);
    }
  } catch {
    message ||= "The program threw a value that can't be displayed.";
  }
  message = message.slice(0, 2000).replaceAll("\x1e", " ");
  const trace = frames.slice(0, 40).join("\n").slice(0, 4000);
  writeAll(2, Buffer.from(`\n\x1eerror ${line}\n${message}\n\x1e\n${trace}\n`));
}

function readHeader(): any {
  const byte = Buffer.alloc(1);
  let text = "";
  while (readSync(0, byte, 0, 1, null) === 1) {
    if (byte[0] === 10) return Number(text);
    text += String.fromCharCode(byte[0]);
  }
  return -1;
}

function readInput(length: any): any {
  const data: any = Buffer.allocUnsafe(length);
  for (let done = 0; done < length; ) {
    const n = readSync(0, data, done, length - done, null);
    if (n === 0) throw new Error("test input ended early");
    done += n;
  }
  return data;
}

function runFunction(name: any, params: any, returns: any): any {
  return (solution: any, r: any, out: any) => {
    const target = solution[name];
    if (typeof target !== "function") throw new Mismatch(`Your code must export a function named ${name}.`);
    const args = params.map((t: any) => decode(t, r));
    const start = now();
    const value = target(...args);
    const spent = now() - start;
    encode(returns, value, out);
    return spent / 1000n;
  };
}

function runClass(name: any, params: any, methods: any): any {
  return (solution: any, r: any, out: any) => {
    const target = solution[name];
    if (typeof target !== "function") throw new Mismatch(`Your code must export a class named ${name}.`);
    let args = params.map((t: any) => decode(t, r));
    let start = now();
    const instance = new target(...args);
    let spent = now() - start;
    for (let n = r.integer(); n > 0; n--) {
      const [method, methodParams, returns] = methods[r.integer()];
      if (typeof instance[method] !== "function") throw new Mismatch(`The class ${name} must define a method named ${method}.`);
      args = methodParams.map((t: any) => decode(t, r));
      start = now();
      const value = instance[method](...args);
      spent += now() - start;
      if (returns) encode(returns, value, out);
    }
    return spent / 1000n;
  };
}

async function main(load: any, run: any): Promise<any> {
  Error.stackTraceLimit = 40;
  let solution: any;
  let loadError: any;
  let failed: any = false;
  try {
    solution = await load();
  } catch (e) {
    loadError = e;
    failed = true;
  }
  for (let index = 0; ; index++) {
    const length = readHeader();
    if (length < 0) break;
    const input = readInput(length);
    let status: any = "ok";
    let output: any = "";
    let micros: any = 0;
    try {
      if (failed) throw loadError;
      const out: any = [];
      micros = run(solution, new Reader(input), out);
      output = out.join(" ");
    } catch (e) {
      status = "runtime_error";
      report(e);
    }
    const body = Buffer.from(output);
    writeAll(3, Buffer.concat([Buffer.from(`${index} ${status} ${micros} ${body.length}\n`), body, Buffer.from("\n")]));
  }
  process.exit(0);
}

