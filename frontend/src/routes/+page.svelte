<script>
	import { onMount } from 'svelte';
	import { browser } from '$app/environment';
	import { contents, categories } from '$lib/api';
	import { fade } from 'svelte/transition';
	import { goto } from '$app/navigation';

	let contentList = [];
	let categoryList = [];
	let selectedCategory = '';
	let selectedStatus = '';
	let selectedType = '';
	let selectedIds = new Set();
	let loading = true;
	let mounted = false;

	async function loadData() {
		if (!mounted) return;
		loading = true;
		const params = {};
		if (selectedCategory) params.categoryId = selectedCategory;
		if (selectedStatus) params.status = selectedStatus;
		if (selectedType) params.type = selectedType;

		contentList = await contents.getAll(params);
		categoryList = await categories.getAll(true);
		loading = false;
	}

	async function batchAction(action) {
		if (selectedIds.size === 0) return;
		await contents.batch({ ids: Array.from(selectedIds), action });
		selectedIds.clear();
		loadData();
	}

	function toggleSelect(id) {
		if (selectedIds.has(id)) {
			selectedIds.delete(id);
		} else {
			selectedIds.add(id);
		}
		selectedIds = new Set(selectedIds);
	}

	function selectAll() {
		if (selectedIds.size === contentList.length) {
			selectedIds = new Set();
		} else {
			selectedIds = new Set(contentList.map((c) => c.id));
		}
	}

	function exportMarkdown(content) {
		if (!browser) return;
		const markdown = `# ${content.title}\n\n*作者: ${content.authorName}*\n*发布时间: ${new Date(content.createdAt).toLocaleDateString()}*\n\n---\n\n查看全文: /content/${content.id}`;
		const blob = new Blob([markdown], { type: 'text/markdown' });
		const url = URL.createObjectURL(blob);
		const a = document.createElement('a');
		a.href = url;
		a.download = `${content.slug}.md`;
		a.click();
		URL.revokeObjectURL(url);
	}

	function onFilterChange() {
		if (mounted) loadData();
	}

	onMount(() => {
		mounted = true;
		loadData();
	});
</script>

<div class="page" in:fade>
	<div class="page-header">
		<h1>文章列表</h1>
		<div class="filters">
			<select bind:value={selectedCategory} on:change={onFilterChange}>
				<option value="">全部分类</option>
				{#each categoryList as cat}
					<option value={cat.id}>{cat.name}</option>
				{/each}
			</select>
			<select bind:value={selectedStatus} on:change={onFilterChange}>
				<option value="">全部状态</option>
				<option value="draft">草稿</option>
				<option value="review">审核中</option>
				<option value="published">已发布</option>
				<option value="offline">已下线</option>
			</select>
			<select bind:value={selectedType} on:change={onFilterChange}>
				<option value="">全部类型</option>
				<option value="article">文章</option>
				<option value="landing">落地页</option>
			</select>
		</div>
	</div>

	<div class="batch-actions">
		<label>
			<input type="checkbox" on:change={selectAll} checked={selectedIds.size === contentList.length && contentList.length > 0} />
			全选
		</label>
		{#if selectedIds.size > 0}
			<span>已选择 {selectedIds.size} 项</span>
			<button class="btn" on:click={() => batchAction('publish')}>批量发布</button>
			<button class="btn" on:click={() => batchAction('offline')}>批量下线</button>
			<button class="btn btn-danger" on:click={() => batchAction('delete')}>批量删除</button>
		{/if}
	</div>

	{#if loading}
		<div class="loading">加载中...</div>
	{:else}
		<div class="content-grid">
			{#each contentList as content}
				<div class="content-card" class:pinned={content.isPinned}>
					<div class="card-header">
						<label>
							<input type="checkbox" checked={selectedIds.has(content.id)} on:change={() => toggleSelect(content.id)} />
						</label>
						<span class="status-badge status-{content.status}">{content.status}</span>
						{#if content.isPinned}
							<span class="pin-badge">📌 置顶</span>
						{/if}
					</div>
					<h3 on:click={() => goto(`/content/${content.id}`)}>{content.title}</h3>
					<div class="card-meta">
						<span>类型: {content.type}</span>
						<span>作者: {content.authorName}</span>
						<span>浏览: {content.viewCount}</span>
						<span>版本: v{content.currentVersion}</span>
					</div>
					<div class="card-actions">
						<button class="btn" on:click={() => goto(`/edit/${content.id}`)}>编辑</button>
						<button class="btn" on:click={() => goto(`/content/${content.id}`)}>查看</button>
						<button class="btn" on:click={() => exportMarkdown(content)}>导出 MD</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	.page-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 24px;
	}

	.filters {
		display: flex;
		gap: 12px;
	}

	.filters select {
		padding: 8px 12px;
		border: 1px solid #ddd;
		border-radius: 6px;
		font-size: 14px;
	}

	.batch-actions {
		background: white;
		padding: 12px 16px;
		border-radius: 8px;
		margin-bottom: 16px;
		display: flex;
		align-items: center;
		gap: 12px;
	}

	.content-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
		gap: 16px;
	}

	.content-card {
		background: white;
		border-radius: 12px;
		padding: 20px;
		box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
		transition: all 0.2s;
	}

	.content-card:hover {
		box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
		transform: translateY(-2px);
	}

	.content-card.pinned {
		border-left: 4px solid #ffc107;
	}

	.card-header {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-bottom: 12px;
	}

	.status-badge {
		padding: 4px 10px;
		border-radius: 12px;
		font-size: 12px;
		font-weight: 500;
	}

	.status-draft {
		background: #e3f2fd;
		color: #1976d2;
	}

	.status-review {
		background: #fff3e0;
		color: #f57c00;
	}

	.status-published {
		background: #e8f5e9;
		color: #388e3c;
	}

	.status-offline {
		background: #f5f5f5;
		color: #616161;
	}

	.pin-badge {
		font-size: 12px;
		color: #ffc107;
	}

	.content-card h3 {
		margin: 0 0 12px 0;
		font-size: 18px;
		cursor: pointer;
		color: #333;
	}

	.content-card h3:hover {
		color: #1976d2;
	}

	.card-meta {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin-bottom: 16px;
		font-size: 13px;
		color: #666;
	}

	.card-actions {
		display: flex;
		gap: 8px;
	}

	.btn {
		padding: 6px 14px;
		border: 1px solid #ddd;
		background: white;
		border-radius: 6px;
		cursor: pointer;
		font-size: 13px;
		transition: all 0.2s;
	}

	.btn:hover {
		background: #f5f5f5;
	}

	.btn-danger {
		background: #fee;
		border-color: #fcc;
		color: #d32f2f;
	}

	.btn-danger:hover {
		background: #fdd;
	}

	.loading {
		text-align: center;
		padding: 48px;
		color: #666;
	}
</style>
