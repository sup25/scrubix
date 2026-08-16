import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, it, expect } from "vitest";
import PasswordInput from "./PasswordInput";

function ControlledPasswordInput() {
  const [value, setValue] = useState("");
  return <PasswordInput label="Password" value={value} onChange={setValue} />;
}

describe("PasswordInput", () => {
  it("hides the visibility toggle while the field is empty", () => {
    render(<ControlledPasswordInput />);
    expect(
      screen.queryByRole("button", { name: /show password/i }),
    ).not.toBeInTheDocument();
  });

  it("shows the toggle once the user starts typing", async () => {
    const user = userEvent.setup();
    render(<ControlledPasswordInput />);

    await user.type(screen.getByLabelText("Password"), "s");

    expect(
      screen.getByRole("button", { name: /show password/i }),
    ).toBeInTheDocument();
  });

  it("toggles the input type between password and text", async () => {
    const user = userEvent.setup();
    render(<ControlledPasswordInput />);

    const input = screen.getByLabelText("Password");
    await user.type(input, "secret");
    expect(input).toHaveAttribute("type", "password");

    await user.click(screen.getByRole("button", { name: /show password/i }));
    expect(input).toHaveAttribute("type", "text");

    await user.click(screen.getByRole("button", { name: /hide password/i }));
    expect(input).toHaveAttribute("type", "password");
  });

  it("hides the toggle again if the field is cleared", async () => {
    const user = userEvent.setup();
    render(<ControlledPasswordInput />);

    const input = screen.getByLabelText("Password");
    await user.type(input, "secret");
    await user.clear(input);

    expect(
      screen.queryByRole("button", { name: /show password/i }),
    ).not.toBeInTheDocument();
  });
});
