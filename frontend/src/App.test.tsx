import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, test } from "vitest";

import { App } from "./App";
import { server } from "./mocks/server";

const show = () =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <App />
    </QueryClientProvider>,
  );

test("shows the state of each component", async () => {
  show();
  expect(await screen.findByRole("heading", { name: "Interview prep" })).toBeVisible();
  expect(screen.getAllByText("ready")).toHaveLength(2);
});

test("explains that the backend is unreachable", async () => {
  server.use(http.get("*/api/v1/health", () => HttpResponse.error()));
  show();
  expect(await screen.findByRole("alert")).toHaveTextContent("Can't reach the backend");
});
