<script>
	import { page } from '$app/stores';
	import { user, setUserRole, setUserName } from '$stores/user';
	import { fade } from 'svelte/transition';
</script>

<div class="app">
	<nav class="navbar">
		<div class="nav-brand">CMS 管理系统</div>
		<div class="nav-links">
			<a href="/" class:active={$page.url.pathname === '/'}>文章列表</a>
			<a href="/create" class:active={$page.url.pathname === '/create'}>新建文章</a>
			<a href="/review" class:active={$page.url.pathname === '/review'}>审核中心</a>
			<a href="/categories" class:active={$page.url.pathname === '/categories'}>分类管理</a>
			<a href="/trash" class:active={$page.url.pathname === '/trash'}>回收站</a>
		</div>
		<div class="user-controls">
			<input
				type="text"
				placeholder="用户名"
				value={$user.username}
				on:input={(e) => setUserName(e.target.value)}
			/>
			<select value={$user.role} on:change={(e) => setUserRole(e.target.value)}>
				<option value="editor">编辑</option>
				<option value="reviewer">审核</option>
				<option value="admin">管理员</option>
			</select>
		</div>
	</nav>

	<main in:fade={{ duration: 200 }} out:fade={{ duration: 200 }}>
		<slot />
	</main>
</div>

<style>
	.app {
		min-height: 100vh;
		background: #f5f7fa;
	}

	.navbar {
		background: white;
		box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
		padding: 0 24px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		height: 60px;
		position: sticky;
		top: 0;
		z-index: 100;
	}

	.nav-brand {
		font-size: 20px;
		font-weight: 600;
		color: #333;
	}

	.nav-links {
		display: flex;
		gap: 8px;
	}

	.nav-links a {
		padding: 8px 16px;
		text-decoration: none;
		color: #666;
		border-radius: 6px;
		transition: all 0.2s;
	}

	.nav-links a:hover {
		background: #f0f2f5;
		color: #333;
	}

	.nav-links a.active {
		background: #e8f0fe;
		color: #1976d2;
	}

	.user-controls {
		display: flex;
		gap: 8px;
		align-items: center;
	}

	.user-controls input,
	.user-controls select {
		padding: 6px 12px;
		border: 1px solid #ddd;
		border-radius: 4px;
		font-size: 14px;
	}

	main {
		max-width: 1400px;
		margin: 0 auto;
		padding: 24px;
	}
</style>
