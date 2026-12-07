import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import {
  MemoryRouter,
  Outlet,
  Route,
  Routes,
  useNavigate,
} from "react-router-dom";
import { expect, test } from "vitest";
import LegacyPanelRoute from "../views/editor/legacyPanelRoute";
import { useEditorDialog } from "./editorPanels";

function Editor() {
  const { dialog, openDialog, closeDialog } = useEditorDialog();
  const navigate = useNavigate();

  return (
    <>
      <div data-testid="dialog">{dialog ?? "none"}</div>
      <button type="button" onClick={() => openDialog("settings")}>
        Open
      </button>
      <button type="button" onClick={closeDialog}>
        Close
      </button>
      <button type="button" onClick={() => navigate(-1)}>
        Back
      </button>
      <Outlet />
    </>
  );
}

function renderAt(path: string) {
  render(
    <MemoryRouter initialEntries={["/messages", path]} initialIndex={1}>
      <Routes>
        <Route path="/messages" element={<div>Messages</div>} />
        <Route path="/editor" element={<Editor />}>
          <Route
            path="settings"
            element={<LegacyPanelRoute panel="settings" />}
          />
        </Route>
      </Routes>
    </MemoryRouter>,
  );
  return userEvent.setup();
}

const dialog = () => screen.getByTestId("dialog").textContent;

test("back closes an open dialog and stays in the editor", async () => {
  const user = renderAt("/editor");

  await user.click(screen.getByRole("button", { name: "Open" }));
  expect(dialog()).toBe("settings");

  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(dialog()).toBe("none");
});

test("closing a dialog doesn't leave an entry for back to stop at", async () => {
  const user = renderAt("/editor");

  await user.click(screen.getByRole("button", { name: "Open" }));
  await user.click(screen.getByRole("button", { name: "Close" }));
  expect(dialog()).toBe("none");

  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(screen.getByText("Messages")).toBeTruthy();
});

test("an old dialog link opens it and closing stays in the editor", async () => {
  const user = renderAt("/editor/settings");
  expect(dialog()).toBe("settings");

  await user.click(screen.getByRole("button", { name: "Close" }));
  expect(dialog()).toBe("none");

  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(screen.getByText("Messages")).toBeTruthy();
});
