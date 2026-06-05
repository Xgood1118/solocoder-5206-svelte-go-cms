<script>
	import { onMount } from 'svelte';
	import { contents, comments as commentsApi } from '$lib/api';
	import { fade } from 'svelte/transition';
	import { goto } from '$app/navigation';

	let reviewContents = [];
	let pendingComments = [];
	let activeTab = 'contents';
	let loading = true;

	async function loadData() {
		loading = true;
		reviewContents = await contents.getAll({ status: 'review' });
		pendingComments = await commentsApi.getPending().catch(() => []);
		loading = false;
	}

	async function approveContent(id) {
		if (confirm('确定要发布这篇文章吗？')) {
			await contents.publish(id);
			loadData();
		}
	}

	async function offlineContent(id) {
		if (confirm('确定要退回草稿吗？')) {
			await contents.update(id, { status: 'draft', body: '' });
			loadData();
		}
	}

	async function approveComment(id) {
		await commentsApi.approve(id);
		loadData();
	}

	onMount(loadData);
</script>

<div class="review-page" in:fade>
	<h1>审核中心</h1>

	<div class="tabs">
		<button class:active={activeTab === 'contents'} on:click={() => activeTab = 'contents'}>待审核文章</button>
		<button class:active={activeTab === 'comments'} on:click={() => activeTab = 'comments'}>待审核评论</button>
	</div>

	{#if loading}
		<div class="loading">加载中...</div>
	{:else if activeTab === 'contents'}
		<div class="review-list">
			{#if reviewContents.length === 0}
				<div class="empty">暂无待审核内容</div>
			{/if}
			{#each reviewContents as content}
				<div class="review-item">
					<div class="item-header">
						<h3 on:click={() => goto(`/content/${content.id}`)}>{content.title}</h3>
						<span class="badge">待审核</span>
					</div>
					<div class="item-meta">
						<span>作者: {content.authorName}</span>
						<span>创建于: {new Date(content.createdAt).toLocaleDateString()}</span>
						<span>浏览: {content.viewCount}</span>
					</div>
					<div class="item-actions">
						<button class="btn btn-success" on:click={() => approveContent(content.id)}>通过并发布</button>
						<button class="btn btn-danger" on:click={() => offlineContent(content.id)}>退回草稿</button>
						<button class="btn" on:click={() => goto(`/edit/${content.id}`)}>查看详情</button>
					</div>
				</div>
			{/each}
		</div>
	{:else}
		<div class="comments-list">
			{#if pendingComments.length === 0}
				<div class="empty">暂无待审核评论</div>
			{/if}
			{#each pendingComments as comment}
				<div class="comment-item">
					<div class="comment-header">
						<span class="comment-author">{comment.username}</span>
						<span class="comment-date">{new Date(comment.createdAt).toLocaleString()}</span>
					</div>
					<div class="comment-content">{comment.content}</div>
					<div class="comment-actions">
						<button class="btn btn-success" on:click={() => approveComment(comment.id)}>通过</button>
						<button class="btn btn-danger" on:click={() => commentsApi.delete(comment.id).then(loadData)}>删除</button>
					</div>
				</div>
			{/each}
		</div>
	{/if}
</div>

<style>
	.review-page {
		max-width: 1000px;
		margin: 0 auto;
	}

	h1 {
		margin-bottom: 24px;
	}

	.tabs {
		display: flex;
		gap: 8px;
		margin-bottom: 24px;
	}

	.tabs button {
		padding: 10px 20px;
		border: 1px solid #ddd;
		background: white;
		border-radius: 6px;
		cursor: pointer;
		font-size: 14px;
	}

	.tabs button.active {
		background: #1976d2;
		color: white;
		border-color: #1976d2;
	}

	.review-list,
	.comments-list {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}

	.review-item {
		background: white;
		padding: 20px;
		border-radius: 12px;
		box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
	}

	.item-header {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-bottom: 12px;
	}

	.item-header h3 {
		margin: 0;
		font-size: 18px;
		cursor: pointer;
		color: #333;
	}

	.item-header h3:hover {
		color: #1976d2;
	}

	.badge {
		padding: 4px 10px;
		background: #fff3e0;
		color: #f57c00;
		border-radius: 12px;
		font-size: 12px;
	}

	.item-meta {
		display: flex;
		gap: 16px;
		font-size: 13px;
		color: #666;
		margin-bottom: 16px;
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

	.comment-item {
		background: white;
		padding: 16px;
		border-radius: 8px;
	}

	.comment-header {
		display: flex;
		justify-content: space-between;
		margin-bottom: 8px;
	}

	.comment-author {
		font-weight: 600;
	}

	.comment-date {
		font-size: 12px;
		color: #999;
	}

	.comment-content {
		margin-bottom: 12px;
	}

	.comment-actions {
		display: flex;
		gap: 8px;
	}

	.empty {
		text-align: center;
		padding: 48px;
		color: #666;
		background: white;
		border-radius: 8px;
	}

	.loading {
		text-align: center;
		padding: 48px;
		color: #666;
	}
</style>
