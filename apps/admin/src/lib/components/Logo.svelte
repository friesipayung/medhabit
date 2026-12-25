<script lang="ts">
	interface Props {
		width?: number;
		decorative?: boolean;
	}

	let { width = 42, decorative = false }: Props = $props();
</script>

<svg
	xmlns="http://www.w3.org/2000/svg"
	viewBox="0 0 64 36"
	{width}
	height={Math.round((width * 36) / 64)}
	role={decorative ? undefined : 'img'}
	aria-hidden={decorative ? 'true' : undefined}
	aria-label={decorative ? undefined : 'MedHabit'}
>
	<title>MedHabit</title>
	<rect x="1.25" y="5.25" width="61.5" height="25.5" rx="12.75" fill="#ffffff" stroke="#a51c16" stroke-width="2.5" />
	<path d="M14 5.25h18v25.5H14A12.75 12.75 0 0 1 1.25 18A12.75 12.75 0 0 1 14 5.25Z" fill="#d4463d" />
	<g fill="#ffc83d" stroke="#8a5200" stroke-width="0.5">
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(0 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(30 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(60 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(90 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(120 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(150 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(180 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(210 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(240 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(270 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(300 32 18)" />
		<ellipse cx="32" cy="8.7" rx="1.8" ry="3" transform="rotate(330 32 18)" />
	</g>
	<circle cx="32" cy="18" r="4.2" fill="#6b3e1d" stroke="#44250f" stroke-width="0.5" />
	<circle cx="32" cy="18" r="1.9" fill="#a56b31" />
	<rect x="1.25" y="5.25" width="61.5" height="25.5" rx="12.75" fill="none" stroke="#a51c16" stroke-width="2.5" />
</svg>
