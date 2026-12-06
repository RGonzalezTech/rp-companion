import {render, screen} from "@testing-library/react";
import {describe, it, expect} from "vitest";
import App from "./App";

describe("App", () => {
  it("renders the RP Companion title", () => {
    render(<App />);
    expect(screen.getByText("RP Companion")).toBeInTheDocument();
  });

  it("renders the subtitle", () => {
    render(<App />);
    expect(screen.getByText("Your WoW roleplay companion")).toBeInTheDocument();
  });
});
