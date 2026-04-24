// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

// https://astro.build/config
export default defineConfig({
	site: 'https://zachbroad.github.io',
	base: '/dns-monitor',
	integrations: [
		starlight({
			title: 'dns-monitor',
			social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/zachbroad/dns-monitor' }],
			sidebar: [
				{
					label: 'Guides',
					items: [
						{ label: 'Getting started', slug: 'guides/getting-started' },
						{ label: 'Docker & deployment', slug: 'guides/docker' },
						{ label: 'MCP server', slug: 'guides/mcp-server' },
					],
				},
				{
					label: 'Reference',
					items: [
						{ label: 'Configuration', slug: 'reference/configuration' },
						{ label: 'CLI', slug: 'reference/cli' },
					],
				},
			],
		}),
	],
});
