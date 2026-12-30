import type { Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { TextArea } from "../../../design/TextField";
import { fieldsFor, isValid, MAX_CUSTOM_INPUTS, type CustomInput } from "./customInputs";
import { Output } from "./Output";

/** The sample tests, and the user's own inputs that Run uses too. */
export function TestCases({
  problem,
  inputs,
  onChange,
  showErrors,
}: {
  problem: Schemas["Problem"];
  inputs: readonly CustomInput[];
  onChange: (inputs: readonly CustomInput[]) => void;
  /** Marks fields that aren't valid JSON. On after the user tries to run them. */
  showErrors: boolean;
}) {
  const fields = fieldsFor(problem.params);
  const add = () => {
    const id = Math.max(0, ...inputs.map((input) => input.id)) + 1;
    onChange([...inputs, { id, values: fields.map(() => "") }]);
    requestAnimationFrame(() => {
      document
        .getElementById(`custom-input-${String(id)}`)
        ?.querySelector("textarea")
        ?.focus();
    });
  };
  return (
    <div className="@container flex flex-col gap-4 px-5 py-3">
      {inputs.map((input, index) => (
        <section
          key={input.id}
          id={`custom-input-${String(input.id)}`}
          aria-labelledby={`custom-input-${String(input.id)}-name`}
          className="flex flex-col gap-2"
        >
          <div className="flex items-center justify-between">
            <h2 id={`custom-input-${String(input.id)}-name`} className="font-semibold">
              Custom input {index + 1}
            </h2>
            <Button
              variant="quiet"
              aria-label={`Remove custom input ${String(index + 1)}`}
              onClick={() => {
                onChange(inputs.filter(({ id }) => id !== input.id));
                document.getElementById("add-custom-input")?.focus();
              }}
            >
              Remove
            </Button>
          </div>
          {fields.map((field, position) => {
            const value = input.values[position] ?? "";
            return (
              <TextArea
                key={field.label}
                label={field.label}
                rows={problem.params.length ? 1 : 4}
                spellCheck={false}
                error={showErrors && !isValid(value) ? field.error : undefined}
                value={value}
                onChange={(event) => {
                  const values = input.values.with(position, event.target.value);
                  onChange(inputs.map((other) => (other === input ? { ...input, values } : other)));
                }}
              />
            );
          })}
        </section>
      ))}
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
        <Button id="add-custom-input" disabled={inputs.length >= MAX_CUSTOM_INPUTS} onClick={add}>
          Add custom input
        </Button>
        <p className="text-sm text-text-secondary">
          Run uses the sample tests and your own inputs. Write values as JSON.
        </p>
      </div>
      {problem.examples.map((example, index) => (
        <section
          key={example.test_id}
          aria-label={`Sample test ${String(index + 1)}`}
          className="flex flex-col gap-2"
        >
          <h2 className="font-semibold">Sample test {index + 1}</h2>
          <Output label="Input" text={example.input} />
          <Output label="Expected" text={example.output} />
        </section>
      ))}
    </div>
  );
}
