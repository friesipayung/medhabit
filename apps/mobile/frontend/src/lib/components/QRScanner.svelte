<script lang="ts">
	import { onMount } from 'svelte';
	import jsQR from 'jsqr';
	import { Camera, CameraOff, Image as ImageIcon } from '@lucide/svelte';

	let { onToken }: { onToken: (token: string) => void } = $props();

	let scanning = $state(false);
	let scanError = $state('');
	let video = $state<HTMLVideoElement | null>(null);
	let fileInput = $state<HTMLInputElement | null>(null);
	let stream: MediaStream | null = null;
	let raf = 0;
	let lastScan = 0;

	onMount(() => () => stopScan());

	async function startScan() {
		scanError = '';
		if (!navigator.mediaDevices?.getUserMedia) {
			scanError = 'Kamera tidak tersedia di perangkat ini. Gunakan kode enam karakter.';
			return;
		}
		try {
			stream = await navigator.mediaDevices.getUserMedia({
				video: { facingMode: { ideal: 'environment' } },
				audio: false
			});
			scanning = true;
			await new Promise((resolve) => setTimeout(resolve, 60));
			if (!video) {
				scanError = 'Pratinjau kamera belum siap. Coba lagi.';
				stopScan();
				return;
			}
			video.srcObject = stream;
			await video.play();
			const canvas = document.createElement('canvas');
			const ctx = canvas.getContext('2d', { willReadFrequently: true });
			if (!ctx) {
				scanError = 'Kamera tidak bisa diproses. Gunakan kode enam karakter.';
				stopScan();
				return;
			}
			const tick = (time: number) => {
				if (!scanning || !video || video.readyState < 2) {
					raf = requestAnimationFrame(tick);
					return;
				}
				if (time - lastScan < 180) {
					raf = requestAnimationFrame(tick);
					return;
				}
				lastScan = time;
				const w = video.videoWidth;
				const h = video.videoHeight;
				if (w && h) {
					canvas.width = w;
					canvas.height = h;
					ctx.drawImage(video, 0, 0, w, h);
					const image = ctx.getImageData(0, 0, w, h);
					const result = jsQR(image.data, w, h, { inversionAttempts: 'dontInvert' });
					const match = result?.data.match(/token=([A-Za-z0-9_-]+)/);
					if (match?.[1]) {
						stopScan();
						onToken(match[1]);
						return;
					}
				}
				raf = requestAnimationFrame(tick);
			};
			raf = requestAnimationFrame(tick);
		} catch {
			scanError = 'Kamera tidak bisa dibuka. Periksa izin kamera lalu coba lagi.';
			stopScan();
		}
	}

	function pickImage() {
		scanError = '';
		fileInput?.click();
	}

	async function onImagePicked(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file) return;
		stopScan();
		scanError = '';
		const url = URL.createObjectURL(file);
		try {
			const img = new Image();
			img.src = url;
			await img.decode();
			const canvas = document.createElement('canvas');
			canvas.width = img.naturalWidth;
			canvas.height = img.naturalHeight;
			const ctx = canvas.getContext('2d', { willReadFrequently: true });
			if (!ctx) {
				scanError = 'Gambar tidak bisa diproses. Gunakan kode enam karakter.';
				return;
			}
			ctx.drawImage(img, 0, 0);
			const image = ctx.getImageData(0, 0, canvas.width, canvas.height);
			const result = jsQR(image.data, canvas.width, canvas.height, { inversionAttempts: 'attemptBoth' });
			const match = result?.data.match(/token=([A-Za-z0-9_-]+)/);
			if (match?.[1]) onToken(match[1]);
			else scanError = 'QR undangan tidak terbaca dari gambar ini. Coba gambar lain atau masukkan kode.';
		} catch {
			scanError = 'Gambar tidak bisa dibaca. Coba gambar lain atau masukkan kode.';
		} finally {
			URL.revokeObjectURL(url);
		}
	}

	function stopScan() {
		scanning = false;
		if (raf) {
			cancelAnimationFrame(raf);
			raf = 0;
		}
		if (stream) {
			stream.getTracks().forEach((track) => track.stop());
			stream = null;
		}
		if (video) video.srcObject = null;
	}
</script>

{#if scanning}
	<div class="scan-stage">
		<video bind:this={video} muted playsinline aria-label="Pratinjau kamera untuk memindai QR"></video>
		<div class="scan-frame"><div class="scan-line"></div></div>
		<p class="scan-hint">Arahkan kamera ke QR undangan</p>
	</div>
	<button class="btn btn-secondary btn-block" type="button" onclick={stopScan}>
		<CameraOff size={19} aria-hidden="true" /> Tutup kamera
	</button>
{:else}
	<button class="btn btn-primary btn-block" type="button" onclick={startScan}>
		<Camera size={19} aria-hidden="true" /> Pindai QR undangan
	</button>
	<input
		bind:this={fileInput}
		class="sr-only"
		type="file"
		accept="image/*"
		tabindex="-1"
		aria-hidden="true"
		onchange={onImagePicked}
	/>
	<button class="btn btn-secondary btn-block" type="button" onclick={pickImage}>
		<ImageIcon size={19} aria-hidden="true" /> Pilih QR dari gambar
	</button>
	{#if scanError}
		<div class="notice notice-info">
			<span class="ic"><CameraOff size={18} aria-hidden="true" /></span>
			<div><b>Pindai QR tidak tersedia</b><p>{scanError}</p></div>
		</div>
	{/if}
{/if}
