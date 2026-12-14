import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { expect, test, vi } from "vitest";
import { ChannelSelect } from "./ChannelSelect";
import GuildOrUserSelect from "./GuildOrUserSelect";
import NamedItemSelect from "./NamedItemSelect";
import PermissionsSelect from "./PermissionsSelect";
import { RoleSelect } from "./RoleSelect";
import { RolesSelect } from "./RolesSelect";
import TimezoneSelect from "./TimezoneSelect";

// Every picker goes through the shared Picker, so these only check that each one is hooked up.

const roles = [
  { id: "a", name: "Admin", managed: false, color: 0, position: 3 },
  { id: "m", name: "Member", managed: false, color: 0, position: 2 },
  { id: "g", name: "Guest", managed: false, color: 0, position: 1 },
];

function withQueries(children: ReactNode) {
  const queryClient = new QueryClient();
  queryClient.setQueryData(["guild", "1", "roles"], {
    success: true,
    data: roles,
  });
  queryClient.setQueryData(["guilds"], {
    success: true,
    data: [{ id: "1", name: "Test Server", icon: null }],
  });
  queryClient.setQueryData(["users", "@me"], {
    success: true,
    data: { id: "9", name: "jack", discriminator: "0", avatar: null },
  });
  return render(
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>,
  );
}

const channel = (id: string, name: string, type: number, parent_id = "") => ({
  id,
  name,
  type,
  position: 0,
  parent_id: parent_id || null,
  user_access: true,
  user_permissions: "0",
  bot_access: true,
  bot_permissions: "0",
  bot_can_send: true,
  bot_can_embed: true,
});

const key = (target: Element, k: string) =>
  fireEvent.keyDown(target, { key: k });
const highlighted = () =>
  document.querySelector("[data-active]")?.textContent?.trim() ?? null;

test("role select", () => {
  const onChange = vi.fn();
  withQueries(<RoleSelect guildId="1" roleId="m" onChange={onChange} />);
  const trigger = screen.getByText("Member");

  key(trigger, "ArrowDown");
  expect(highlighted()).toBe("Member");
  key(trigger, "ArrowDown");
  key(trigger, "Enter");

  expect(onChange).toHaveBeenCalledWith("g");
  expect(screen.queryByText("Admin")).not.toBeInTheDocument();
});

test("roles select stays open to toggle several roles", () => {
  const onChange = vi.fn();
  withQueries(<RolesSelect guildId="1" roleIds={[]} onChange={onChange} />);
  const trigger = screen.getByText("Select roles");

  key(trigger, "ArrowDown");
  key(trigger, " ");

  expect(onChange).toHaveBeenCalledWith(["a"]);
  expect(screen.getByText("Guest")).toBeInTheDocument();
});

test("permissions select jumps to a permission by typing", () => {
  const onChange = vi.fn();
  render(<PermissionsSelect permissions="0" onChange={onChange} />);
  const trigger = screen.getByText("Select permissions");

  key(trigger, "ArrowDown");
  for (const c of "ban") key(trigger, c);
  expect(highlighted()).toBe("BAN MEMBERS");
  key(trigger, "Enter");

  expect(onChange).toHaveBeenCalledWith("4");
});

test("timezone select picks the best match of the search", () => {
  const onChange = vi.fn();
  render(<TimezoneSelect value="UTC" onChange={onChange} />);

  key(screen.getByText("UTC"), "ArrowDown");
  const input = screen.getByRole("textbox");
  fireEvent.change(input, { target: { value: "chicago" } });
  expect(highlighted()).toBe("America/Chicago");
  key(input, "Enter");

  expect(onChange).toHaveBeenCalledWith("America/Chicago");
});

test("server or user select", () => {
  const onChange = vi.fn();
  withQueries(<GuildOrUserSelect value="user" onChange={onChange} />);

  key(screen.getByText("jack"), "ArrowDown");
  key(screen.getAllByText("jack")[0], "ArrowDown");
  key(screen.getAllByText("jack")[0], "Enter");

  expect(onChange).toHaveBeenCalledWith("1");
});

test("saved message and form select", () => {
  const onChange = vi.fn();
  render(
    <NamedItemSelect
      guildId="1"
      items={[
        { id: "x", name: "Welcome" },
        { id: "y", name: "Rules" },
      ]}
      value="x"
      onChange={onChange}
      placeholder="Select saved message"
      emptyText="No saved messages"
    />,
  );
  const trigger = screen.getByText("Welcome");

  key(trigger, "ArrowUp");
  key(trigger, "End");
  key(trigger, "Enter");

  expect(onChange).toHaveBeenCalledWith("y");
});

test("channel select opens a forum's posts with Arrow Right", () => {
  const queryClient = new QueryClient();
  queryClient.setQueryData(["guild", "1", "channels"], {
    success: true,
    data: [channel("f", "support", 15), channel("p", "bug-report", 11, "f")],
  });
  queryClient.setQueryData(["guilds"], { success: true, data: [] });
  const onChange = vi.fn();
  render(
    <QueryClientProvider client={queryClient}>
      <ChannelSelect guildId="1" channelId={null} onChange={onChange} />
    </QueryClientProvider>,
  );

  const trigger = screen.getByText("Select channel");
  key(trigger, "ArrowDown");
  expect(screen.queryByText("bug-report")).not.toBeInTheDocument();

  key(trigger, "ArrowRight");
  key(trigger, "ArrowDown");
  expect(highlighted()).toContain("bug-report");
  key(trigger, "Enter");

  expect(onChange).toHaveBeenCalledWith("p");
});

test("picking from the channel search gives the focus back to its button", async () => {
  const queryClient = new QueryClient();
  queryClient.setQueryData(["guild", "1", "channels"], {
    success: true,
    data: [channel("r", "rules", 0), channel("g", "general", 0)],
  });
  queryClient.setQueryData(["guilds"], { success: true, data: [] });
  const onChange = vi.fn();
  render(
    <QueryClientProvider client={queryClient}>
      <ChannelSelect guildId="1" channelId={null} onChange={onChange} />
    </QueryClientProvider>,
  );

  const trigger = screen.getByRole("button", { name: "Select channel" });
  key(trigger, "ArrowDown");
  const input = screen.getByRole("textbox");
  input.focus();
  fireEvent.change(input, { target: { value: "gen" } });
  key(input, "Enter");

  expect(onChange).toHaveBeenCalledWith("g");
  await waitFor(() => expect(trigger).toHaveFocus());
});
