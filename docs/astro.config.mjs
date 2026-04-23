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
						{ label: 'Example Guide', slug: 'guides/example' },
					],
				},
				{
					label: 'Reference',
					autogenerate: { directory: 'reference' },
				},
			],
		}),
	],
});
