import { describe, expect, it } from "vitest";
import { defaultTitle, getPageTitle } from "./pageTitle";

describe("getPageTitle", () => {
  it("prefers the longer path", () => {
    expect(getPageTitle("/tools")).toBe("Free Discord Tools | Embed Generator");
    expect(getPageTitle("/tools/snowflake")).toBe(
      "Discord Snowflake Decoder | Embed Generator",
    );
  });

  it("keeps the editor's title for the templates a first visit opens", () => {
    expect(getPageTitle("/editor/new")).toBe(getPageTitle("/editor"));
    expect(getPageTitle("/editor/open")).toBe(getPageTitle("/editor"));
  });

  it("titles the other pages by their name", () => {
    expect(getPageTitle("/messages")).toBe("Saved Messages | Embed Generator");
    expect(getPageTitle("/commands")).toBe("Commands | Embed Generator");
    expect(getPageTitle("/forms")).toBe("Forms | Embed Generator");
    expect(getPageTitle("/sticky")).toBe("Sticky Messages | Embed Generator");
    expect(getPageTitle("/events")).toBe("Event Triggers | Embed Generator");
    expect(getPageTitle("/premium")).toBe("Premium | Embed Generator");
    expect(getPageTitle("/app-settings")).toBe(
      "App Settings | Embed Generator",
    );
  });

  it("titles the settings tabs as server settings", () => {
    expect(getPageTitle("/settings")).toBe("Server Settings | Embed Generator");
    expect(getPageTitle("/settings/webhooks")).toBe(
      "Server Settings | Embed Generator",
    );
  });

  it("titles the editor routes by what they open", () => {
    expect(getPageTitle("/editor/assistant")).toBe(
      "AI Assistant | Embed Generator",
    );
    expect(getPageTitle("/editor/json")).toBe("JSON Code | Embed Generator");
    expect(getPageTitle("/editor/share")).toBe(
      "Share Message | Embed Generator",
    );
    expect(getPageTitle("/editor/share/abc123")).toBe(
      "Shared Message | Embed Generator",
    );
  });

  it("matches whole path segments, in any case", () => {
    expect(getPageTitle("/formsx")).toBe(defaultTitle);
    expect(getPageTitle("/Forms")).toBe("Forms | Embed Generator");
    expect(getPageTitle("/")).toBe(defaultTitle);
  });
});
