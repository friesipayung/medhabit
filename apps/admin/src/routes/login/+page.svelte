<script lang="ts">
	import { tick } from 'svelte';
	import { goto } from '$app/navigation';
	import { ArrowRight, CircleExclamationPoint, Eye, EyeOff, LoaderCircle, LockKeyhole } from '@lucide/svelte';

	import { ApiError, loginAdmin } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';
	import Logo from '#lib/components/Logo.svelte';

	type LoginStep = 'email' | 'password';

	let step = $state<LoginStep>('email');
	let email = $state('');
	let password = $state('');
	let showPassword = $state(false);
	let submitting = $state(false);
	let error = $state('');
	let emailInput = $state<HTMLInputElement>();
	let passwordInput = $state<HTMLInputElement>();

	function isValidEmail(value: string): boolean {
		return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);
	}

	function backToEmail() {
		step = 'email';
		password = '';
		showPassword = false;
		error = '';
		void tick().then(() => emailInput?.focus());
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) return;
		error = '';

		const cleanEmail = email.trim();
		if (step === 'email') {
			if (!cleanEmail) {
				error = 'Email admin wajib diisi.';
				return;
			}
			if (!isValidEmail(cleanEmail)) {
				error = 'Format email belum benar. Contoh: nama@medhabit.fhs.my.id.';
				return;
			}
			email = cleanEmail;
			step = 'password';
			password = '';
			error = '';
			await tick();
			passwordInput?.focus();
			return;
		}

		if (!password) {
			error = 'Kata sandi wajib diisi.';
			return;
		}

		submitting = true;
		try {
			const result = await loginAdmin(cleanEmail, password);
			auth.setUser(result.user);
			password = '';
			await goto(auth.homePath(), { replace: true });
		} catch (err) {
			if (err instanceof ApiError) {
				if (err.status === 429) {
					error = err.message;
				} else if (err.status === 401 || err.status === 403) {
					error = 'Email atau kata sandi tidak cocok. Periksa lalu coba lagi.';
				} else {
					error = err.message;
				}
			} else {
				error = 'Tidak dapat menghubungi server. Periksa koneksi lalu coba lagi.';
			}
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>Masuk · MedHabit Admin</title>
</svelte:head>

<div class="login-stack">
	<div class="login-brand">
		<Logo width={74} />
		<h1>MedHabit Admin</h1>
		<p>Masuk untuk mengelola pengguna, katalog obat, dan jejak audit layanan MedHabit.</p>
	</div>

	<div class="login-card">
		<form onsubmit={submit} novalidate>
			{#if error}
				<div class="error-box" role="alert" style="margin-bottom: 16px;">
					<CircleExclamationPoint aria-hidden="true" />
					<span>{error}</span>
				</div>
			{/if}

			{#if step === 'email'}
				<div style="margin-bottom: 18px;">
					<label class="label" for="admin-email">Email admin</label>
					<input
						class="input"
						id="admin-email"
						name="email"
						type="email"
						autocomplete="username"
						inputmode="email"
						placeholder="nama@medhabit.fhs.my.id"
						bind:value={email}
						bind:this={emailInput}
						aria-invalid={error ? 'true' : undefined}
						required
					/>
				</div>

				<button class="btn btn-primary" type="submit" style="width: 100%;">
					Lanjut
					<ArrowRight size={16} aria-hidden="true" />
				</button>
			{:else}
				<div class="email-summary">
					<div style="min-width: 0;">
						<div class="section-label">Email admin</div>
						<div class="email-summary-value">{email}</div>
					</div>
					<button class="btn btn-ghost btn-sm" type="button" onclick={backToEmail} disabled={submitting}>
						Ubah
					</button>
				</div>

				<div style="margin-bottom: 18px;">
					<label class="label" for="admin-password">Kata sandi</label>
					<div class="password-wrap">
						<input
							class="input"
							id="admin-password"
							name="password"
							type={showPassword ? 'text' : 'password'}
							autocomplete="current-password"
							placeholder="Masukkan kata sandi"
							bind:value={password}
							bind:this={passwordInput}
							aria-invalid={error ? 'true' : undefined}
							disabled={submitting}
							required
						/>
						<button
							class="password-toggle"
							type="button"
							aria-label={showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
							aria-pressed={showPassword}
							onclick={() => (showPassword = !showPassword)}
							disabled={submitting}
						>
							{#if showPassword}
								<EyeOff size={17} aria-hidden="true" />
							{:else}
								<Eye size={17} aria-hidden="true" />
							{/if}
						</button>
					</div>
				</div>

				<button class="btn btn-primary" type="submit" style="width: 100%;" disabled={submitting}>
					{#if submitting}
						<LoaderCircle class="spin" size={16} aria-hidden="true" />
						Memeriksa…
					{:else}
						<LockKeyhole size={16} aria-hidden="true" />
						Masuk
					{/if}
				</button>
			{/if}
		</form>
	</div>

	<p class="login-foot">Akses hanya untuk admin MedHabit yang terdaftar. Jangan bagikan kredensial admin.</p>
</div>
