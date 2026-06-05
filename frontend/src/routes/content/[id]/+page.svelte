<script>
	import { onMount } from 'svelte';
	import { contents, versions, comments as commentsApi } from '$lib/api';
	import { user } from '$stores/user';
	import { fade } from 'svelte/transition';
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';
	import { marked } from 'marked';

	export let data;

	let content = null;
	let versionList = [];
	let commentList = [];
	let currentVersion = null;
	let showVersions = false;
	let newComment = '';
	let replyTo = null;
	let replyText = '';
	let loading = true;

	async function loadData() {
		loading = true;
		const contentId = $page.params.id;
		content = await contents.get(contentId);
		versionList = await versions.getAll(contentId);
		commentList = await commentsApi.getAll(contentId);
		
		if (versionList.length > 0) {
			currentVersion = versionList.find(v => v.versionNumber === content.currentVersion) || versionList[0];
		}
		loading = false;
	}

	async function switchToVersion(versionId) {
		if (confirm('切换到此版本将创建一个新版本，确定继续吗？')) {
			await versions.switch(content.id, versionId);
			loadData();
			showVersions = false;
		}
	}

	async function submitComment() {
		if (!newComment.trim()) return;
		await commentsApi.create(content.id, { content: newComment, parentId: '' });
		newComment = '';
		loadData();
	}

	async function submitReply(commentId) {
		if (!replyText.trim()) return;
		await commentsApi.create(content.id, { content: replyText, parentId: commentId });
		replyTo = null;
		replyText = '';
		loadData();
	}

	async function likeComment(commentId) {
		await commentsApi.like(commentId);
		loadData();
	}

	$: htmlContent = currentVersion ? marked.parse(currentVersion.body || '') : '';

	onMount(loadData);
</script>

{#if loading}
	<div class="loading">加载中...</div>
{:else if content}
	<div class="content-detail" in:fade>
		{#if content.landingFields?.bannerImageUrl}
			<div class="banner">
				<img src={content.landingFields.bannerImageUrl} alt="banner" />
			</div>
		{/if}

		<div class="content-header">
			<h1>{content.title}</h1>
			<div class="meta">
				<span class="status-badge" class:status-{content.status}>{content.status}</span>
				<span>作者: {content.authorName}</span>
				<span>创建于: {new Date(content.createdAt).toLocaleDateString()}</span>
				<span>浏览: {content.viewCount}</span>
				<span>当前版本: v{content.currentVersion}</span>
			</div>
		</div>

		<div class="action-bar">
			<button class="btn" on:click={() => goto(`/edit/${content.id}`)}>编辑</button>
			<button class="btn" on:click={() => showVersions = !showVersions}>
				{showVersions ? '隐藏' : '查看'}历史版本 ({versionList.length})
			</button>
			<button class="btn" on:click={() => contents.publish(content.id).then(loadData)}>发布</button>
		</div>

		{#if showVersions}
			<div class="version-panel" in:fade>
				<h3>历史版本</h3>
				<div class="version-list">
					{#each versionList as version}
						<div class="version-item" class:active={version.id === currentVersion?.id}>
							<div class="version-info">
								<span class="version-num">v{version.versionNumber}</span>
								<span class="version-title">{version.title}</span>
								<span class="version-author">{version.authorName}</span>
								<span class="version-date">{new Date(version.createdAt).toLocaleString()}</span>
							</div>
							{#if version.id !== currentVersion?.id}
								<button class="btn-small" on:click={() => switchToVersion(version.id)}>切换到此版本</button>
							{/if}
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<div class="content-body">
			{@html htmlContent}
		</div>

		{#if content.landingFields?.ctaText}
			<div class="cta-section">
				<a href={content.landingFields.ctaLink} class="cta-button">{content.landingFields.ctaText}</a>
			</div>
		{/if}

		<div class="comments-section">
			<h3>评论 ({commentList.filter(c => !c.parentId).length})</h3>
			
			{#if $user.username && $user.username !== 'Guest'}
				<div class="comment-form">
					<textarea bind:value={newComment} placeholder="写下你的评论..."></textarea>
					<button class="btn btn-primary" on:click={submitComment}>发表评论</button>
				</div>
			{:else}
				<p class="login-prompt">请在顶部设置用户名后发表评论</p>
			{/if}

			<div class="comments-list">
				{#each commentList.filter(c => !c.parentId) as comment}
					<div class="comment-item" in:fade>
						<div class="comment-header">
							<span class="comment-author">{comment.username}</span>
							<span class="comment-date">{new Date(comment.createdAt).toLocaleString()}</span>
							<button class="like-btn" on:click={() => likeComment(comment.id)}>
								👍 {comment.likeCount}
							</button>
						</div>
						<div class="comment-content">{comment.content}</div>
						{#if $user.username && $user.username !== 'Guest'}
							<button class="reply-btn" on:click={() => replyTo = replyTo === comment.id ? null : comment.id}>
								回复
							</button>
						{/if}

						{#if replyTo === comment.id}
							<div class="reply-form">
								<textarea bind:value={replyText} placeholder="回复..."></textarea>
								<div class="reply-actions">
									<button class="btn-small" on:click={() => submitReply(comment.id)}>发送</button>
									<button class="btn-small" on:click={() => replyTo = null}>取消</button>
								</div>
							</div>
						{/if}

						{#each commentList.filter(c => c.parentId === comment.id) as reply}
							<div class="reply-item">
								<div class="comment-header">
									<span class="comment-author">{reply.username}</span>
									<span class="comment-date">{new Date(reply.createdAt).toLocaleString()}</span>
								</div>
								<div class="comment-content">{reply.content}</div>
							</div>
						{/each}
					</div>
				{/each}
			</div>
		</div>
	</div>
{/if}

<style>
	.content-detail {
		background: white;
		border-radius: 12px;
		overflow: hidden;
	}

	.banner img {
		width: 100%;
		height: 300px;
		object-fit: cover;
	}

	.content-header {
		padding: 32px;
		border-bottom: 1px solid #eee;
	}

	.content-header h1 {
		margin: 0 0 16px 0;
		font-size: 32px;
	}

	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		font-size: 14px;
		color: #666;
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

	.action-bar {
		padding: 16px 32px;
		border-bottom: 1px solid #eee;
		display: flex;
		gap: 12px;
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

	.btn-small {
		padding: 4px 10px;
		font-size: 12px;
	}

	.version-panel {
		padding: 24px 32px;
		background: #f9fafb;
		border-bottom: 1px solid #eee;
	}

	.version-list {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.version-item {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 12px 16px;
		background: white;
		border-radius: 8px;
		border: 1px solid #eee;
	}

	.version-item.active {
		border-color: #1976d2;
		background: #e3f2fd;
	}

	.version-info {
		display: flex;
		gap: 16px;
		font-size: 13px;
	}

	.version-num {
		font-weight: 600;
		color: #1976d2;
	}

	.content-body {
		padding: 32px;
		line-height: 1.8;
	}

	.content-body :global(h1),
	.content-body :global(h2),
	.content-body :global(h3) {
		margin-top: 24px;
		margin-bottom: 16px;
	}

	.content-body :global(p) {
		margin-bottom: 16px;
	}

	.content-body :global(code) {
		background: #f5f5f5;
		padding: 2px 6px;
		border-radius: 4px;
	}

	.content-body :global(pre) {
		background: #1e1e1e;
		color: #d4d4d4;
		padding: 16px;
		border-radius: 8px;
		overflow-x: auto;
	}

	.cta-section {
		padding: 32px;
		text-align: center;
		background: #f9fafb;
	}

	.cta-button {
		display: inline-block;
		padding: 14px 32px;
		background: #1976d2;
		color: white;
		text-decoration: none;
		border-radius: 8px;
		font-size: 18px;
		font-weight: 600;
	}

	.comments-section {
		padding: 32px;
		border-top: 1px solid #eee;
	}

	.comment-form textarea {
		width: 100%;
		padding: 12px;
		border: 1px solid #ddd;
		border-radius: 8px;
		resize: vertical;
		min-height: 100px;
		margin-bottom: 12px;
	}

	.login-prompt {
		color: #666;
		font-size: 14px;
	}

	.comments-list {
		display: flex;
		flex-direction: column;
		gap: 16px;
		margin-top: 24px;
	}

	.comment-item {
		padding: 16px;
		background: #f9fafb;
		border-radius: 8px;
	}

	.comment-header {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-bottom: 8px;
	}

	.comment-author {
		font-weight: 600;
	}

	.comment-date {
		font-size: 12px;
		color: #999;
	}

	.like-btn,
	.reply-btn {
		background: none;
		border: none;
		cursor: pointer;
		font-size: 13px;
		color: #666;
	}

	.like-btn:hover,
	.reply-btn:hover {
		color: #1976d2;
	}

	.reply-item {
		margin-top: 12px;
		margin-left: 24px;
		padding: 12px;
		background: white;
		border-radius: 6px;
		border-left: 3px solid #ddd;
	}

	.reply-form {
		margin-top: 12px;
	}

	.reply-form textarea {
		width: 100%;
		padding: 8px;
		border: 1px solid #ddd;
		border-radius: 6px;
		resize: vertical;
		min-height: 60px;
		margin-bottom: 8px;
	}

	.reply-actions {
		display: flex;
		gap: 8px;
	}

	.loading {
		text-align: center;
		padding: 48px;
		color: #666;
	}
</style>
