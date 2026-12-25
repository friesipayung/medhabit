import { defineConfig } from 'vite';
import { sveltekit } from '@sveltejs/kit/vite';
import adapter from '@sveltejs/adapter-static';
import wails from '@wailsio/runtime/plugins/vite';

export default defineConfig({
	plugins: [
		sveltekit({
			adapter: adapter({ pages: 'dist', assets: 'dist', fallback: 'index.html' })
		}),
		wails('./bindings')
	],
	resolve: {
		alias: {
			'#lib': '/src/lib'
		}
	},
	server: {
		host: '127.0.0.1',
		port: Number(process.env.WAILS_VITE_PORT) || 9245,
		strictPort: true
	}
});
