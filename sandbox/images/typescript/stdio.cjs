// Loaded before every program. When a pipe is full, Node keeps output in memory until the event loop runs. A busy program
// would then lose what it printed or run out of memory. These streams wait for the reader instead.
"use strict";
const { writeSync } = require("node:fs");
const { Writable } = require("node:stream");
const { isMainThread } = require("node:worker_threads");

// A worker thread loads this file too. Its own streams send everything to the main thread and must stay as they are.
for (const [name, fd] of isMainThread ? [["stdout", 1], ["stderr", 2]] : []) {
  const stream = new Writable({
    decodeStrings: true,
    write(chunk, _encoding, done) {
      try {
        for (let sent = 0; sent < chunk.length; ) {
          try {
            sent += writeSync(fd, chunk, sent);
          } catch (e) {
            if (e.code !== "EAGAIN") throw e;
          }
        }
        done();
      } catch (e) {
        done(e);
      }
    },
  });
  stream.fd = fd;
  Object.defineProperty(process, name, { configurable: true, enumerable: true, get: () => stream });
}
