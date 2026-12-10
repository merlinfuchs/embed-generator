import { themes as prismThemes } from "prism-react-renderer";
import type { Config } from "@docusaurus/types";
import type * as Preset from "@docusaurus/preset-classic";
import componentEmbeds from "./plugins/component-embeds";

// Where the newsletter form posts to. Left unset, the site has no signup form and no
// /newsletter page, so self-hosted builds don't collect emails for message.style.
const newsletterUrl = process.env.NEWSLETTER_URL || "";

const config: Config = {
  title: "Embed Generator",
  tagline: "The visual editor for Discord messages. Free and open source.",
  // Search engines and DuckDuckGo look for /favicon.ico and skip SVG icons.
  favicon: "favicon.ico",

  // Set the production url of your site here
  url: "https://message.style",
  // Set the /<baseUrl>/ pathname under which your site is served
  // For GitHub pages deployment, it is often '/<projectName>/'
  baseUrl: "/",
  // Pages build as foo.html, which Caddy and the embedded server serve at /foo.
  trailingSlash: false,

  // GitHub pages deployment config.
  // If you aren't using GitHub pages, you don't need these.
  organizationName: "merlinfuchs", // Usually your GitHub org/user name.
  projectName: "embed-generator", // Usually your repo name.

  headTags: [
    {
      tagName: "link",
      attributes: {
        rel: "icon",
        type: "image/svg+xml",
        href: "/img/favicon.svg",
      },
    },
    {
      tagName: "link",
      attributes: {
        rel: "icon",
        type: "image/png",
        sizes: "192x192",
        href: "/img/logo-192.png",
      },
    },
    {
      tagName: "script",
      attributes: { type: "application/ld+json" },
      innerHTML: JSON.stringify({
        "@context": "https://schema.org",
        "@type": "SoftwareApplication",
        name: "Embed Generator",
        url: "https://message.style",
        applicationCategory: "UtilitiesApplication",
        operatingSystem: "Web",
        description:
          "Visual editor for Discord embeds, buttons and select menus. Send messages through webhooks or a bot, save them, schedule them.",
        offers: [
          { "@type": "Offer", price: "0", priceCurrency: "USD", name: "Free" },
          {
            "@type": "Offer",
            price: "4.99",
            priceCurrency: "USD",
            name: "Premium",
            description: "Per server, monthly",
          },
        ],
        author: { "@type": "Person", name: "Merlin Fuchs" },
      }),
    },
  ],

  customFields: { newsletterUrl },

  onBrokenLinks: "throw",
  onBrokenMarkdownLinks: "warn",

  // Even if you don't use internalization, you can use this field to set useful
  // metadata like html lang. For example, if your site is Chinese, you may want
  // to replace "en" with "zh-Hans".
  i18n: {
    defaultLocale: "en",
    locales: ["en"],
  },

  presets: [
    [
      "classic",
      /** @type {import('@docusaurus/preset-classic').Options} */
      {
        docs: {
          sidebarPath: require.resolve("./sidebars.js"),
          // Please change this to your repo.
          // Remove this to remove the "edit this page" links.
          editUrl:
            "https://github.com/merlinfuchs/embed-generator/tree/main/embedg-site/",
        },
        pages: {
          // Docusaurus's default excludes, which this list replaces.
          exclude: [
            "**/_*.{js,jsx,ts,tsx,md,mdx}",
            "**/_*/**",
            "**/*.test.{js,jsx,ts,tsx}",
            "**/__tests__/**",
            ...(newsletterUrl ? [] : ["**/newsletter.tsx"]),
          ],
        },
        blog: {
          showReadingTime: true,
          // Please change this to your repo.
          // Remove this to remove the "edit this page" links.
          editUrl:
            "https://github.com/merlinfuchs/embed-generator/tree/main/embedg-site/",
        },
        sitemap: {
          ignorePatterns: [
            "/blog/tags/**",
            "/blog/archive",
            "/blog/authors",
            // noindex, see src/pages
            "/cookies",
            "/imprint",
            "/privacy",
            "/refund",
            "/terms",
          ],
        },
        theme: {
          customCss: require.resolve("./src/css/global.css"),
        },
      } satisfies Preset.Options,
    ],
  ],

  themeConfig:
    /** @type {import('@docusaurus/preset-classic').ThemeConfig} */
    {
      metadata: [
        {
          name: "description",
          content:
            "Create embed messages for your Discord server with ease and give them your own branding using webhooks.",
        },
        {
          name: "og:site_name",
          content: "message.style",
        },
        {
          name: "twitter:card",
          content: "summary_large_image",
        },
        {
          name: "theme-color",
          content: "#1e1f22",
        },
      ],

      colorMode: {
        defaultMode: "dark",
        disableSwitch: true,
        respectPrefersColorScheme: false,
      },

      // The social card. Discord's media proxy caches images by URL, so bump the version whenever
      // og.png is regenerated (assets/og/gen.py), here, in embedg-app/index.html and in
      // embedg-app/pages.ts, or link previews keep showing the old image.
      image: "img/og.png?v=2",
      navbar: {
        title: "Embed Generator",
        logo: {
          alt: "Embed Generator",
          src: "img/logo-tile.svg",
          className: "rounded-lg",
        },
        items: [
          {
            to: "features",
            label: "Features",
            position: "left",
          },
          {
            type: "docSidebar",
            sidebarId: "tutorialSidebar",
            position: "left",
            label: "Docs",
          },
          {
            to: "pricing",
            label: "Pricing",
            position: "left",
          },
          {
            to: "blog",
            label: "Blog",
            position: "left",
          },
          {
            href: "https://message.style/discord",
            label: "Discord",
            position: "right",
          },
          {
            href: "https://github.com/merlinfuchs/embed-generator",
            label: "GitHub",
            position: "right",
          },
          {
            href: "https://message.style/app/editor",
            label: "Open App",
            position: "right",
            className: "navbar__item--cta",
          },
        ],
      },
      footer: {
        style: "dark",
        links: [
          {
            title: "Product",
            items: [
              { label: "Open App", href: "https://message.style/app/editor" },
              { label: "Pricing", to: "/pricing" },
              { label: "Documentation", to: "/docs" },
              { label: "Blog", to: "/blog" },
              { label: "Changelog", to: "/changelog" },
              { label: "Discord Webhook Sender", to: "/features/discord-webhooks" },
              { label: "Scheduled Messages", to: "/features/scheduled-messages" },
              { label: "Sticky Messages", to: "/features/sticky-messages" },
              { label: "Components V2", to: "/features/components-v2" },
              { label: "Buttons & Role Menus", to: "/features/interactive-components" },
              { label: "Forms", to: "/features/forms" },
              { label: "All Features", to: "/features" },
            ],
          },
          {
            title: "Community",
            items: [
              {
                label: "GitHub",
                href: "https://message.style/source",
              },
              {
                label: "Discord",
                href: "https://message.style/discord",
              },
              {
                label: "Status",
                href: "https://status.message.style",
              },
            ],
          },
          {
            title: "Legal",
            items: [
              {
                label: "Terms of Service",
                to: "/terms",
              },
              {
                label: "Privacy Policy",
                to: "/privacy",
              },
              {
                label: "Refund Policy",
                to: "/refund",
              },
              {
                label: "Cookies",
                to: "/cookies",
              },
              {
                label: "Imprint",
                to: "/imprint",
              },
            ],
          },
        ],
        copyright: `Copyright © ${new Date().getFullYear()} Merlin Fuchs & Contributors | Not affiliated with or endorsed by Discord Inc.`,
      },
      prism: {
        theme: prismThemes.github,
        darkTheme: prismThemes.dracula,
      },
    } satisfies Preset.ThemeConfig,

  plugins: [
    componentEmbeds,
    async function myPlugin(context, options) {
      return {
        name: "docusaurus-tailwindcss",
        configurePostCss(postcssOptions) {
          // Appends TailwindCSS and AutoPrefixer.
          postcssOptions.plugins.push(require("tailwindcss"));
          postcssOptions.plugins.push(require("autoprefixer"));
          return postcssOptions;
        },
      };
    },
    // The pricing page loads the plans from the API. In development the API runs on its own port.
    function apiProxy() {
      return {
        name: "api-proxy",
        configureWebpack(_config, isServer) {
          if (isServer) return {};
          // Docusaurus merges devServer into the dev server's options. Webpack's type doesn't have it.
          const devServer = {
            proxy: [
              {
                context: ["/api"],
                target: process.env.API_URL ?? "http://127.0.0.1:8080",
              },
            ],
          };
          return { devServer } as object;
        },
      };
    },
  ],

  clientModules: ["./src/analytics.ts"],
};

module.exports = config;
