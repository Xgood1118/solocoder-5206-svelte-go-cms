<script>
	import { onMount } from 'svelte';
	import { contents } from '$lib/api';
	import { fade } from 'svelte/transition';
	import { goto } from '$app/navigation';

	let trashList = [];
	let loading = true;

	async function loadData() {
		loading = true;
		trashList = await contents.getAll({ trash: 'true' });
		loading = false;
	}

	function getDaysRemaining(deletedAt) {
		if (!deletedAt) return 30;
		const deleteDate = new Date(deletedAt);
		const expireDate = new Date(deleteDate.getTime() + 30 * 24 * 60 * 60 * 1000);
		const remaining = Math.ceil((expireDate - new Date()) / (24 * 60 * 60 * 1000));
		return Math.max(0, remaining);
	}

	async function restoreContent(id) {
		if (confirm('确定要恢复这篇文章吗？')) {
			await contents.restore(id);
			loadData();
		}
	}

	async function permanentDelete(id) {
		if (confirm('确定要永久删除吗？此操作不可撤销！')) {
			await contents.permanentDelete(id);
			loadData();
		}
	}

	onMount(loadData);
</script>

<div class="trash-page" in:fade>
	<h1>回收站</h1>
	<p class="description">删除的内容将保留 30 天，之后将被永久删除。</p>

	{#if loading}
		<div class="loading">加载中...</div>
	{:else if trashList.length === 0}
		<div class="empty">回收站是空的</div>
	{:else}
		<div class="trash-list">
			{#each trashList as content}
				<div class="trash-item">
					<div class="item-info">
						<h3>{content.title}</h3>
						<div class="item-meta">
							<span>删除于: {new Date(content.deletedAt).toLocaleDateString()}</span>
							<span class="days-remaining" class:danger={getDaysRemaining(content.deletedAt) <= 7}>
								距离彻底删除还有 {getDaysRemaining(content.deletedAt)} 天
							</span>
						</div>
					</div>
					<div class="item-actions">
						<button class="btn btn-success" on:click={() => restoreContent(content.id)}>恢复</button>
						<button class="btn btn-danger" on:click={() => permanentDelete(content.id)}>永久删除</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	.trash-page {
		max-width: 1000px;
		margin: 0 auto;
	}

	h1 {
		margin-bottom: 8px;
	}

	.description {
		color: #666;
		margin-bottom: 24px;
	}

	.trash-list {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.trash-item {
		background: white;
		padding: 16px;
		border-radius: 8px;
		display: flex;
		justify-content: space-between;
		align-items: center;
	}

	.item-info h3 {
		margin: 0 0 8px 0;
		font-size: 16px;
	}

	.item-meta {
		display: flex;
		gap: 16px;
		font-size: 13px;
		color: #666;
	}

	.days-remaining {
		color: #666;
	}

	.days-remaining.danger {
		color: #f44336;
		font-weight: 500;
	}

	.item-actions {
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
	}

	.btn:hover {
		background: #f5f5f5;
	}

	.btn-success {
		background: #4caf50;
		color: white;
		border-color: #4caf50;
	}

	.btn-danger {
		background: #f44336;
		color: white;
		border-color: #f44336;
	}

	.empty,
	.loading {
		text-align: center;
		padding: 48px;
		color: #666;
		background: white;
		border-radius: 8px;
	}
</style>
