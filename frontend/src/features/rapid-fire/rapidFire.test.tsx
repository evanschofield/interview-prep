import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";

import type { TutorSlot } from "../../shell/tutor";
import { TutorSlotContext } from "../../shell/tutor";
import { Question } from "./Question";
import type { Item } from "./session";

vi.mock("@tanstack/react-router", () => ({
  Link: ({ children }: { children: string }) => <a href="/lesson">{children}</a>,
}));

const slot: TutorSlot = {
  page: { page_type: "app", page_id: "app" },
  isOpen: false,
  setOpen: vi.fn(),
  setPage: vi.fn(),
};
const item: Item = {
  item_id: 7,
  format: "complexity",
  topic: "sorting",
  difficulty: "easy",
  prompt: "What does `f` print?\n\n```python\nfor x in f(3):\n    print(x)\n```",
  options: ["`O(1)` and **no** more", "O(1) and no more"],
};

function show(current: Parameters<typeof Question>[0]["current"]) {
  const onAnswer = vi.fn();
  const onNext = vi.fn();
  render(
    <TutorSlotContext value={slot}>
      <main>
        <Question current={current} busy={false} onAnswer={onAnswer} onNext={onNext} last={false} />
      </main>
    </TutorSlotContext>,
  );
  return { onAnswer, onNext, user: userEvent.setup() };
}

test("renders a fenced code block in the prompt and inline code in an option", async () => {
  const { onAnswer, user } = show({ item });
  expect(document.querySelector("pre")).toHaveTextContent("for x in f(3): print(x)");
  expect(screen.getAllByRole("button", { name: "O(1) and no more" })).toHaveLength(2);
  expect(screen.getAllByRole("button")[0]?.querySelector("code")).toHaveTextContent("O(1)");
  await user.keyboard("2");
  expect(onAnswer).toHaveBeenCalledWith({ option: 1 });
});

test("marks the right option by its index, not by its text", () => {
  // Both options look the same once they are drawn.
  show({
    item,
    option: 0,
    reveal: {
      correct: false,
      correct_option: 1,
      answer: "O(1) and no more",
      explanation: "Because.",
      lesson_slug: "x",
    },
  });
  const [first, second] = screen.getAllByRole("listitem");
  expect(within(first as HTMLElement).getByText("Your answer")).toBeDefined();
  expect(within(second as HTMLElement).getByText("Right answer")).toBeDefined();
  expect(screen.getByText("Not right")).toBeDefined();
});

test("a digit in the reason isn't an answer", async () => {
  const { onAnswer, user } = show({
    item: { ...item, format: "true_false", options: ["True", "False"] },
  });
  await user.type(screen.getByRole("textbox"), "In 2 steps");
  expect(onAnswer).not.toHaveBeenCalled();
  await user.click(screen.getByRole("button", { name: "False" }));
  expect(onAnswer).toHaveBeenCalledWith({ option: 1, reason: "In 2 steps" });
});
