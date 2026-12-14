import { expect, test } from "vitest";
import { parseMessageWithAction } from "./importSchema";
import { COMPONENTS_V2_FLAG, messageSchema } from "./schema";

/** A message the way Discord returns one, nulls and all. */
const discordMessage = {
  content: "Hello",
  username: null,
  avatar_url: null,
  tts: null,
  embeds: [
    {
      title: "Title",
      description: null,
      url: null,
      color: 123,
      footer: { text: "Footer", icon_url: null },
      author: null,
      fields: [{ name: "Name", value: "Value", inline: null }],
    },
  ],
};

test("nulls from Discord become absent fields", () => {
  const message = parseMessageWithAction(discordMessage);

  expect(message.username).toBeUndefined();
  expect(message.embeds[0].description).toBeUndefined();
  expect(message.embeds[0].footer?.icon_url).toBeUndefined();
  expect(message.embeds[0].fields[0].inline).toBeUndefined();
  expect(message.tts).toBe(false);
});

test("ids are filled in for anything that arrives without one", () => {
  const message = parseMessageWithAction(discordMessage);

  expect(typeof message.embeds[0].id).toBe("number");
  expect(typeof message.embeds[0].fields[0].id).toBe("number");
});

test("a value the editor would reject still imports", () => {
  const message = parseMessageWithAction({
    content: "x".repeat(3000),
    embeds: [{ description: "y", url: "not a url" }],
  });

  // Importing keeps what arrived, so the editor can show it...
  expect(message.content).toHaveLength(3000);
  expect(message.embeds[0].url).toBe("not a url");

  // ...and the strict schema is what refuses to send it.
  const result = messageSchema.safeParse(message);
  expect(result.success).toBe(false);
});

test("buttons get the action set they reference", () => {
  const message = parseMessageWithAction({
    content: "",
    components: [
      {
        type: 1,
        components: [
          { type: 2, style: 1, label: "Click", action_set_id: "set-1" },
        ],
      },
    ],
  });

  expect(message.actions).toHaveProperty("set-1");
  expect(message.actions["set-1"]).toEqual({ actions: [] });
});

test("select options get their action sets too", () => {
  const message = parseMessageWithAction({
    content: "",
    components: [
      {
        type: 1,
        components: [
          {
            type: 3,
            options: [
              { label: "One", action_set_id: "set-a" },
              { label: "Two", action_set_id: "set-b" },
            ],
          },
        ],
      },
    ],
  });

  expect(Object.keys(message.actions).sort()).toEqual(["set-a", "set-b"]);
});

test("existing action sets are left alone", () => {
  const message = parseMessageWithAction({
    content: "",
    components: [
      {
        type: 1,
        components: [
          { type: 2, style: 1, label: "Click", action_set_id: "set-1" },
        ],
      },
    ],
    actions: {
      "set-1": {
        actions: [
          {
            type: 1,
            id: 7,
            text: "hi",
            public: false,
            allow_role_mentions: false,
          },
        ],
      },
    },
  });

  expect(message.actions["set-1"].actions).toHaveLength(1);
});

test("a components v2 message imports with its tree intact", () => {
  const message = parseMessageWithAction({
    content: "",
    flags: 1 << 15,
    components: [
      {
        type: 17,
        components: [
          { type: 10, content: "Text" },
          {
            type: 9,
            components: [{ type: 10, content: "Section" }],
            accessory: {
              type: 11,
              media: { url: "https://message.style/a.png" },
            },
          },
          { type: 14, divider: null, spacing: null },
        ],
      },
    ],
  });

  const container = message.components[0] as {
    type: number;
    components: { type: number }[];
  };
  expect(container.type).toBe(17);
  expect(container.components.map((c) => c.type)).toEqual([10, 9, 14]);
});

test("buttons nested in a container get an action set", () => {
  const message = parseMessageWithAction({
    content: "",
    flags: 1 << 15,
    components: [
      {
        type: 17,
        components: [
          {
            type: 9,
            components: [{ type: 10, content: "Section" }],
            accessory: { type: 2, style: 1, label: "Accessory" },
          },
          {
            type: 1,
            components: [
              { type: 2, style: 1, label: "Nested" },
              {
                type: 3,
                options: [{ label: "Option", value: "a" }],
              },
            ],
          },
        ],
      },
    ],
  });

  // One for the accessory, one for the button, one for the select option.
  expect(Object.keys(message.actions)).toHaveLength(3);
});

test("a container with no components imports", () => {
  const message = parseMessageWithAction({
    content: "",
    flags: 1 << 15,
    components: [{ type: 17, components: [] }],
  });

  expect(message.components).toHaveLength(1);
});

test("a message with components v2 components is components v2 without the flag", () => {
  const message = parseMessageWithAction({
    content: "",
    flags: 0,
    components: [
      { type: 17, components: [{ type: 10, content: "Text" }] },
      { type: 1, components: [{ type: 2, style: 1, label: "Button" }] },
    ],
  });

  expect(message.flags & COMPONENTS_V2_FLAG).toBe(COMPONENTS_V2_FLAG);
});

test("other flags stay when components v2 is inferred", () => {
  const message = parseMessageWithAction({
    flags: 1 << 2,
    components: [{ type: 10, content: "Text" }],
  });

  expect(message.flags).toBe(COMPONENTS_V2_FLAG | (1 << 2));
});

test("a message with only action rows stays without components v2", () => {
  const message = parseMessageWithAction({
    components: [
      { type: 1, components: [{ type: 2, style: 1, label: "Button" }] },
    ],
  });

  expect(message.flags).toBe(0);
});

test("content and embeds become components when components v2 is inferred", () => {
  const message = parseMessageWithAction({
    content: "Hello",
    embeds: [
      {
        title: "Title",
        url: "https://a.io",
        description: "Description",
        color: 123,
        fields: [{ name: "Name", value: "Value" }],
        footer: { text: "Footer" },
        thumbnail: { url: "https://a.io/thumb.png" },
        image: { url: "https://a.io/image.png" },
      },
      { image: { url: "https://a.io/only.png" } },
      {},
    ],
    components: [{ type: 10, content: "Text" }],
  });

  expect(message.content).toBe("");
  expect(message.embeds).toEqual([]);
  expect(message.components).toMatchObject([
    { type: 10, content: "Hello" },
    {
      type: 17,
      accent_color: 123,
      components: [
        {
          type: 9,
          components: [
            {
              type: 10,
              content:
                "### [Title](https://a.io)\nDescription\n**Name**\nValue\n-# Footer",
            },
          ],
          accessory: { type: 11, media: { url: "https://a.io/thumb.png" } },
        },
        { type: 12, items: [{ media: { url: "https://a.io/image.png" } }] },
      ],
    },
    {
      type: 17,
      components: [
        { type: 12, items: [{ media: { url: "https://a.io/only.png" } }] },
      ],
    },
    { type: 10, content: "Text" },
  ]);
});

test("a container leaves out the fixed timestamp the time of sending replaced", () => {
  const message = parseMessageWithAction({
    embeds: [
      {
        description: "Description",
        footer: { text: "Footer" },
        timestamp: "2026-01-01T00:00:00Z",
        timestamp_now: true,
      },
    ],
    components: [{ type: 10, content: "Text" }],
  });

  expect(message.components).toMatchObject([
    { type: 17, components: [{ type: 10, content: "Description\n-# Footer" }] },
    { type: 10, content: "Text" },
  ]);
});

test("an empty embed timestamp is no timestamp", () => {
  const message = parseMessageWithAction({
    embeds: [{ title: "Title", timestamp: "" }],
  });

  expect(message.embeds[0].timestamp).toBeUndefined();
});

test("a response keeps the message it carries", () => {
  const message = parseMessageWithAction({
    content: "Click below",
    actions: {
      set: {
        actions: [
          { type: 7, id: 1, message: { content: "Thanks!", embeds: null } },
        ],
      },
    },
  });

  expect(message.actions.set.actions[0]).toMatchObject({
    type: 7,
    message: { content: "Thanks!", embeds: [] },
  });
  expect(message.actions.set.actions[0]).not.toHaveProperty("target_id");
});

test("role actions keep all of their roles", () => {
  const message = parseMessageWithAction({
    content: "Pick your roles",
    actions: {
      several: {
        actions: [{ type: 3, target_id: "1", role_ids: ["1", "2"] }],
      },
      older: { actions: [{ type: 2, target_id: "3", role_ids: null }] },
      roleIdsOnly: { actions: [{ type: 4, role_ids: ["4", "5"] }] },
    },
  });

  expect(message.actions.several.actions[0]).toMatchObject({
    target_id: "1",
    role_ids: ["1", "2"],
  });
  expect(message.actions.older.actions[0]).toMatchObject({ target_id: "3" });
  expect(message.actions.roleIdsOnly.actions[0]).toMatchObject({
    target_id: "4",
    role_ids: ["4", "5"],
  });
  expect(messageSchema.safeParse(message).success).toBe(true);
});
