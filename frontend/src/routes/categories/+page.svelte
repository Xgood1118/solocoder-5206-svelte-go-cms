<script>
	import { onMount } from 'svelte';
	import { categories } from '$lib/api';
	import { fade } from 'svelte/transition';
	import { user } from '$stores/user';

	let categoryTree = [];
	let categoryFlat = [];
	let loading = true;
	let showForm = false;
	let name = '';
	let slug = '';
	let parentId = '';
	let sortWeight = 0;

	let showMergeForm = false;
	let mergeSource = '';
	let mergeTarget = '';

	async function loadData() {
		loading = true;
		categoryTree = await categories.getAll(false);
		categoryFlat = await categories.getAll(true);
		loading = false;
	}

	async function handleCreate() {
		if (!name) return;

		await categories.create({
			name,
			slug: slug || name.toLowerCase().replace(/\s+/g, '-'),
			parentId,
			sortWeight
		});

		name = '';
		slug = '';
		parentId = '';
		sortWeight = 0;
		showForm = false;
		loadData();
	}

	async function handleDelete(id) {
		if (confirm('确定要删除这个分类吗？')) {
			await categories.delete(id);
			loadData();
		}
	}

	async function handleMerge() {
		if (!mergeSource || !mergeTarget) {
			alert('请选择源分类和目标分类');
			return;
		}
		if (mergeSource === mergeTarget) {
			alert('源分类和目标分类不能相同');
			return;
		}
		if (confirm('确定要合并吗？源分类下的所有文章将移到目标分类，源分类将被删除。')) {
			await categories.merge(mergeSource, mergeTarget);
			showMergeForm = false;
			mergeSource = '';
			mergeTarget = '';
			loadData();
		}
	}

	function renderCategory(cat, level = 0) {
		return { ...cat, level, children: cat.children?.map(c => renderCategory(c, level + 1)) || [] };
	}

	onMount(loadData);
</script>

<div class="categories-page" in:fade>
	<div class="page-header">
		<h1>分类管理</h1>
		<div class="header-actions">
			{#if $user.role === 'admin'}
				<button class="btn" on:click={() => showMergeForm = !showMergeForm}>合并分类</button>
				<button class="btn btn-primary" on:click={() => showForm = !showForm}>新建分类</button>
			{/if}
		</div>
	</div>

	{#if showForm}
		<div class="form-panel" in:fade>
			<h3>新建分类</h3>
			<div class="form-grid">
				<div class="form-group">
					<label>名称</label>
					<input type="text" bind:value={name} placeholder="分类名称" />
				</div>
				<div class="form-group">
					<label>Slug</label>
					<input type="text" bind:value={slug} placeholder="留空自动生成" />
				</div>
				<div class="form-group">
					<label>父分类</label>
					<select bind:value={parentId}>
						<option value="">无 (一级分类)</option>
						{#each categoryFlat.filter(c => !c.parentId) as cat}
							<option value={cat.id}>{cat.name}</option>
						{/each}
					</select>
				</div>
				<div class="form-group">
					<label>排序权重 (越大越靠前)</label>
					<input type="number" bind:value={sortWeight} />
				</div>
			</div>
			<div class="form-actions">
				<button class="btn" on:click={() => showForm = false}>取消</button>
				<button class="btn btn-primary" on:click={handleCreate}>创建</button>
			</div>
		</div>
	{/if}

	{#if showMergeForm}
		<div class="form-panel" in:fade>
			<h3>合并分类</h3>
			<div class="form-grid">
				<div class="form-group">
					<label>源分类 (将被删除)</label>
					<select bind:value={mergeSource}>
						<option value="">选择源分类</option>
						{#each categoryFlat as cat}
							<option value={cat.id}>{cat.name}</option>
						{/each}
					</select>
				</div>
				<div class="form-group">
					<label>目标分类</label>
					<select bind:value={mergeTarget}>
						<option value="">选择目标分类</option>
						{#each categoryFlat as cat}
							<option value={cat.id}>{cat.name}</option>
						{/each}
					</select>
				</div>
			</div>
			<div class="form-actions">
				<button class="btn" on:click={() => showMergeForm = false}>取消</button>
				<button class="btn btn-danger" on:click={handleMerge}>合并</button>
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="loading">加载中...</div>
	{:else}
		<div class="category-list">
			{#each categoryTree as cat}
				<div class="category-item">
					<div class="category-header">
						<span class="category-name">{cat.name}</span>
						<span class="category-slug">({cat.slug})</span>
						<span class="category-weight">权重: {cat.sortWeight}</span>
						{#if $user.role === 'admin'}
							<button class="btn-small" on:click={() => handleDelete(cat.id)}>删除</button>
						{/if}
					</div>
					{#if cat.children?.length}
						<div class="category-children">
							{#each cat.children as child}
								<div class="category-item child">
									<span class="category-name">{child.name}</span>
									<span class="category-slug">({child.slug})</span>
									<span class="category-weight">权重: {child.sortWeight}</span>
									{#if $user.role === 'admin'}
										<button class="btn-small" on:click={() => handleDelete(child.id)}>删除</button>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	.categories-page {
		max-width: 800px;
		margin: 0 auto;
	}

	.page-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 24px;
	}

	.header-actions {
		display: flex;
		gap: 8px;
	}

	.btn {
		padding: 8px 16px;
		border: 1px solid #ddd;
		background: white;
		border-radius: 6px;
		cursor: pointer;
		font-size: 14px;
	}

	.btn:hover {
		background: #f5f5f5;
	}

	.btn-primary {
		background: #1976d2;
		color: white;
		border-color: #1976d2;
	}

	.btn-danger {
		background: #f44336;
		color: white;
		border-color: #f44336;
	}

	.btn-small {
		padding: 4px 10px;
		font-size: 12px;
	}

	.form-panel {
		background: white;
		padding: 20px;
		border-radius: 12px;
		margin-bottom: 24px;
	}

	.form-grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 16px;
		margin-bottom: 16px;
	}

	.form-group label {
		display: block;
		margin-bottom: 8px;
		font-weight: 500;
	}

	.form-group input,
	.form-group select {
		width: 100%;
		padding: 8px 12px;
		border: 1px solid #ddd;
		border-radius: 6px;
		box-sizing: border-box;
	}

	.form-actions {
		display: flex;
		gap: 8px;
		justify-content: flex-end;
	}

	.category-list {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.category-item {
		background: white;
		padding: 16px;
		border-radius: 8px;
	}

	.category-header {
		display: flex;
		align-items: center;
		gap: 12px;
	}

	.category-item.child {
		margin-left: 24px;
		background: #f9fafb;
	}

	.category-name {
		font-weight: 600;
		font-size: 16px;
	}

	.category-slug,
	.category-weight {
		font-size: 13px;
		color: #666;
	}

	.category-children {
		margin-top: 12px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.loading {
		text-align: center;
		padding: 48px;
		color: #666;
	}
</style>
