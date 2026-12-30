import { useEffect, useState, type ReactNode } from "react";

import type { Token } from "./highlight";
import { Scrollable } from "./Scrollable";

/** The box around code that isn't editable. */
export function CodeFrame({ children }: { children: ReactNode }) {
  return (
    <Scrollable label="Code" className="rounded-sm border border-border bg-surface">
      <pre className="w-fit px-3 py-2 font-mono text-sm leading-normal">{children}</pre>
    </Scrollable>
  );
}

/** Read-only code. Colors arrive after the parsers load, and the text shows right away. */
export function CodeBlock({ code, language }: { code: string; language?: string | undefined }) {
  const [result, setResult] = useState<{ source: string; tokens: Token[] }>();
  const source = `${language ?? ""}\n${code}`;

  useEffect(() => {
    if (!language) return;
    let current = true;
    import("./highlight").then(
      ({ tokenize }) => {
        if (current) setResult({ source, tokens: tokenize(code, language) });
      },
      () => {
        // Colors are optional. The plain text stays.
      },
    );
    return () => {
      current = false;
    };
  }, [code, language, source]);

  return (
    <CodeFrame>
      <code>
        {result?.source === source
          ? result.tokens.map((token, index) =>
              token.className ? (
                <span key={index} className={token.className}>
                  {token.text}
                </span>
              ) : (
                token.text
              ),
            )
          : code}
      </code>
    </CodeFrame>
  );
}
