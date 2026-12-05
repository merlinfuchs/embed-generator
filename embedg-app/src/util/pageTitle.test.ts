import { describe, expect, it } from "vitest";
import { defaultTitle, getPageTitle } from "./pageTitle";

describe("getPageTitle", () => {
  it("titles every page", () => {
    expect(getPageTitle("/editor")).toBe("Message Editor | Embed Generator");
    expect(getPageTitle("/messages")).toBe("Saved Messages | Embed Generator");
    expect(getPageTitle("/commands")).toBe("Custom Commands | Embed Generator");
    expect(getPageTitle("/forms")).toBe("Forms | Embed Generator");
    expect(getPageTitle("/scheduled")).toBe(
      "Scheduled Messages | Embed Generator",
    );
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
    expect(getPageTitle("/editor/json")).toBe("JSON Editor | Embed Generator");
    expect(getPageTitle("/editor/share/abc123")).toBe(
      "Share Message | Embed Generator",
    );
  });

  it("titles the tools", () => {
    expect(getPageTitle("/tools")).toBe("Utility Tools | Embed Generator");
    expect(getPageTitle("/tools/snowflake")).toBe(
      "Snowflake Decoder | Embed Generator",
    );
  });

  it("doesn't match a path that only starts with the same letters", () => {
    expect(getPageTitle("/formsx")).toBe(defaultTitle);
    expect(getPageTitle("/")).toBe(defaultTitle);
  });
});
