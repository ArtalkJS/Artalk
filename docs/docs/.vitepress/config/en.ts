import { defineConfig } from 'vitepress'

export const en = defineConfig({
  lang: 'en-US',
  description:
    'A fast, lightweight, self-hosted open-source comment system built with Go and Vanilla JS for blogs, static sites, and web apps.',

  themeConfig: {
    sidebar: {
      '/en/guide/': [
        {
          text: 'Quick Start',
          collapsed: false,
          items: [
            { text: 'Introduction', link: '/en/guide/intro.md' },
            { text: 'Deployment', link: '/en/guide/deploy.md' },
            { text: 'Data Migration', link: '/en/guide/transfer.md' },
          ],
        },
        {
          text: 'Core Guides',
          collapsed: false,
          items: [
            { text: 'Sidebar', link: '/en/guide/frontend/sidebar.md' },
            { text: 'Email Notifications', link: '/en/guide/backend/email.md' },
            { text: 'Push Notifications', link: '/en/guide/backend/admin_notify.md' },
            { text: 'Social Sign-In', link: '/en/guide/frontend/auth.md' },
            { text: 'Comment Moderation', link: '/en/guide/backend/moderator.md' },
            { text: 'CAPTCHA', link: '/en/guide/backend/captcha.md' },
            { text: 'Image Upload', link: '/en/guide/backend/img-upload.md' },
            { text: 'Accounts and Multi-Site', link: '/en/guide/backend/multi-site.md' },
            { text: 'Relative Paths', link: '/en/guide/backend/relative-path.md' },
          ],
        },
        {
          text: 'Advanced Guides',
          collapsed: false,
          items: [
            { text: 'Emoticons', link: '/en/guide/frontend/emoticons.md' },
            { text: 'Page Views', link: '/en/guide/frontend/pv.md' },
            { text: 'LaTeX', link: '/en/guide/frontend/latex.md' },
            { text: 'Image Lightbox', link: '/en/guide/frontend/lightbox.md' },
            { text: 'Image Lazy Loading', link: '/en/guide/frontend/img-lazy-load.md' },
            { text: 'Voting', link: '/en/guide/frontend/voting.md' },
            { text: 'IP Region', link: '/en/guide/frontend/ip-region.md' },
            { text: 'Multi-Language', link: '/en/guide/frontend/i18n.md' },
            { text: 'Annotations', link: '/en/guide/frontend/annotation.md' },
            { text: 'Developer Documentation', link: '/en/develop/index.md' },
          ],
        },
        {
          text: 'Configuration',
          collapsed: false,
          items: [
            { text: 'Environment Variables', link: '/en/guide/env.md' },
            { text: 'Configuration File', link: '/en/guide/backend/config.md' },
            { text: 'Client Configuration', link: '/en/guide/frontend/config.md' },
          ],
        },
        {
          text: 'Deployment Details',
          collapsed: false,
          items: [
            { text: 'Daemon', link: '/en/guide/backend/daemon.md' },
            { text: 'Reverse Proxy', link: '/en/guide/backend/reverse-proxy.md' },
            {
              text: 'Build from Source',
              link: 'https://github.com/ArtalkJS/Artalk/blob/master/CONTRIBUTING.md',
            },
            { text: 'Upgrades', link: '/en/guide/backend/update.md' },
            { text: 'Docker', link: '/en/guide/backend/docker.md' },
          ],
        },
        {
          text: 'More',
          collapsed: true,
          items: [{ text: 'Privacy and cookies', link: '/en/privacy.md' }],
        },
      ],
      '/en/develop/': [
        {
          text: 'Developer Documentation',
          items: [
            { text: 'Overview', link: '/en/develop/index.md' },
            {
              text: 'Contributing Guide',
              link: 'https://github.com/ArtalkJS/Artalk/blob/master/CONTRIBUTING.md',
              target: '_blank',
            },
            { text: 'Blog Integration', link: '/en/develop/import-blog.md' },
            { text: 'Framework Integration', link: '/en/develop/import-framework.md' },
            { text: 'Client API', link: '/en/develop/fe-api.md' },
            { text: 'Client Events', link: '/en/develop/event.md' },
            { text: 'Client Types', link: 'https://artalk.js.org/typedoc/' },
            { text: 'Plugin Development', link: '/en/develop/plugin.md' },
            { text: 'Compatibility', link: '/en/develop/compatibility.md' },
            {
              text: 'HTTP API',
              link: 'https://artalk.js.org/http-api.html',
            },
          ],
        },
      ],
    },

    nav: [
      {
        text: 'Introduction',
        link: '/en/guide/intro',
      },
      {
        text: 'Deployment',
        link: '/en/guide/deploy',
      },
      {
        text: 'Configuration',
        link: '/en/guide/backend/config',
      },
      {
        text: 'Migration',
        link: '/en/guide/transfer',
      },
      {
        text: 'Development',
        link: '/en/develop/',
      },
    ],

    editLink: {
      pattern: 'https://github.com/ArtalkJS/Artalk/edit/master/docs/docs/:path',
      text: 'Edit this page',
    },
  },
})
