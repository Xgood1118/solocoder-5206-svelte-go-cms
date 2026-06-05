<script>
	import { onMount } from 'svelte';
	import { contents, categories, upload, versions } from '$lib/api';
	import { fade } from 'svelte/transition';
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';

	let content = null;
	let title = '';
	let slug = '';
	let type = 'article';
	let categoryId = '';
	let body = '';
	let isPinned = false;
	let scheduledAt = '';
	let status = 'draft';
	let categoryList = [];
	let versionList = [];
	let showVersions = false;
	
	let landingBannerUrl = '';
	let landingCtaText = '';
	let landingCtaLink = '';
	let landingAbTestGroup = '';

	let loading = false;
	let initialLoading = true;

	async function loadData() {
		initialLoading = true;
		const contentId = $page.params.id;
		content = await contents.get(contentId);
		categoryList = await categories.getAll(true);
		versionList = await versions.getAll(contentId);

		title = content.title;
		slug = content.slug;
		type = content.type;
		categoryId = content.categoryId;
		status = content.status;
		isPinned = content.isPinned;
		scheduledAt = content.scheduledAt ? content.scheduledAt.slice(0, 16) : '';

		if (content.landingFields) {
			landingBannerUrl = content.landingFields.bannerImageUrl || '';
			landingCtaText = content.landingFields.ctaText || '';
			landingCtaLink = content.landingFields.ctaLink || '';
			landingAbTestGroup = content.landingFields.abTestGroupId || '';
		}

		const currentVersion = versionList.find(v => v.versionNumber === content.currentVersion);
		if (currentVersion) {
			body = currentVersion.body;
		}

		initialLoading = false;
	}

	async function handleImageUpload(e) {
		const file = e.target.files?.[0];
		if (!file) return;

		const result = await upload.image(file);
		body += `\n![image](${result.url})\n`;
	}

	function handlePaste(e) {
		const items = e.clipboardData?.items;
		if (!items) return;

		for (const item of items) {
			if (item.type.startsWith('image/')) {
				e.preventDefault();
				const file = item.getAsFile();
				if (file) {
					upload.image(file).then(result => {
						body += `\n![image](${result.url})\n`;
					});
				}
				break;
			}
		}
	}

	async function handleSubmit() {
		if (!title || !body) {
			alert('请填写标题和内容');
			return;
		}

		loading = true;
		try {
			const data = {
				title,
				slug,
				categoryId,
				body,
				status,
				isPinned,
				scheduledAt: scheduledAt ? new Date(scheduledAt) : null
			};

			if (type === 'landing') {
				data.landingFields = {
					bannerImageUrl: landingBannerUrl,
					ctaText: landingCtaText,
					ctaLink: landingCtaLink,
					abTestGroupId: landingAbTestGroup
				};
			}

			await contents.update(content.id, data);
			alert('保存成功！');
			loadData();
		} catch (err) {
			alert('保存失败: ' + err.message);
		} finally {
			loading = false;
		}
	}

	async function publishContent() {
		await contents.publish(content.id);
		alert('发布成功！');
		loadData();
	}

	async function deleteContent() {
		if (confirm('确定要删除这篇文章吗？它将被移到回收站。')) {
			await contents.delete(content.id);
			goto('/');
		}
	}

	onMount(loadData);
</script>

{#if initialLoading}
	<div class="loading">加载中...</div>
{:else if content}
	<div class="edit-page" in:fade>
		<div class="page-header">
			<h1>编辑内容</h1>
			<div class="header-actions">
				<button class="btn" on:click={() => showVersions = !showVersions}>
					{showVersions ? '隐藏' : '查看'}版本历史
				</button>
				<button class="btn btn-success" on:click={publishContent}>发布</button>
				<button class="btn btn-danger" on:click={deleteContent}>删除</button>
			</div>
		</div>

		{#if showVersions}
			<div class="version-panel" in:fade>
				<h3>版本历史</h3>
				<div class="version-list">
					{#each versionList as version}
						<div class="version-item">
							<span class="version-num">v{version.versionNumber}</span>
							<span class="version-title">{version.title}</span>
							<span class="version-author">{version.authorName}</span>
							<span class="version-date">{new Date(version.createdAt).toLocaleString()}</span>
						</div>
					{/each}
				</div>
			</div>
		{/if}

		<form class="editor-form" on:submit|preventDefault={handleSubmit}>
			<div class="form-grid">
				<div class="main-section">
					<div class="form-group">
						<label>标题</label>
						<input type="text" bind:value={title} placeholder="输入标题" />
					</div>

					<div class="form-group">
						<label>Slug</label>
						<input type="text" bind:value={slug} />
					</div>

					<div class="form-group">
						<label>内容 (Markdown) - 支持拖拽或粘贴图片</label>
						<textarea
							bind:value={body}
							placeholder="输入内容，支持 Markdown 格式..."
							on:paste={handlePaste}
						></textarea>
						<input type="file" accept="image/*" on:change={handleImageUpload} id="image-upload" />
						<label for="image-upload" class="upload-btn">上传图片</label>
					</div>

					{#if type === 'landing'}
						<div class="landing-fields">
							<h3>落地页专属字段</h3>
							<div class="form-group">
								<label>横幅图片 URL</label>
								<input type="text" bind:value={landingBannerUrl} />
							</div>
							<div class="form-group">
								<label>CTA 按钮文字</label>
								<input type="text" bind:value={landingCtaText} />
							</div>
							<div class="form-group">
								<label>CTA 跳转链接</label>
								<input type="text" bind:value={landingCtaLink} />
							</div>
							<div class="form-group">
								<label>AB 测试分组 ID</label>
								<input type="text" bind:value={landingAbTestGroup} />
							</div>
						</div>
					{/if}
				</div>

				<div class="side-section">
					<div class="form-group">
						<label>内容类型</label>
						<input type="text" value={type} disabled />
					</div>

					<div class="form-group">
						<label>分类</label>
						<select bind:value={categoryId}>
							<option value="">选择分类</option>
							{#each categoryList as cat}
								<option value={cat.id}>{cat.name}</option>
							{/each}
						</select>
					</div>

					<div class="form-group">
						<label>状态</label>
						<select bind:value={status}>
							<option value="draft">草稿</option>
							<option value="review">审核中</option>
							<option value="published">已发布</option>
							<option value="offline">已下线</option>
						</select>
					</div>

					<div class="form-group">
						<label class="checkbox-label">
							<input type="checkbox" bind:checked={isPinned} />
							置顶
						</label>
					</div>

					<div class="form-group">
						<label>定时发布时间</label>
						<input type="datetime-local" bind:value={scheduledAt} />
					</div>

					<button type="submit" class="btn btn-primary" disabled={loading}>
						{loading ? '保存中...' : '保存修改'}
					</button>
				</div>
			</div>
		</form>
	</div>
{/if}

<style>
	.edit-page {
		max-width: 1200px;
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

	.btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.version-panel {
		background: white;
		padding: 20px;
		border-radius: 12px;
		margin-bottom: 24px;
	}

	.version-list {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	.version-item {
		display: flex;
		gap: 16px;
		padding: 12px 16px;
		background: #f9fafb;
		border-radius: 6px;
		font-size: 13px;
	}

	.version-num {
		font-weight: 600;
		color: #1976d2;
	}

	.editor-form {
		background: white;
		border-radius: 12px;
		padding: 24px;
	}

	.form-grid {
		display: grid;
		grid-template-columns: 1fr 300px;
		gap: 24px;
	}

	.form-group {
		margin-bottom: 20px;
	}

	.form-group label {
		display: block;
		margin-bottom: 8px;
		font-weight: 500;
		color: #333;
	}

	.form-group input,
	.form-group select,
	.form-group textarea {
		width: 100%;
		padding: 10px 12px;
		border: 1px solid #ddd;
		border-radius: 6px;
		font-size: 14px;
		box-sizing: border-box;
	}

	.form-group input:disabled {
		background: #f5f5f5;
		color: #666;
	}

	.form-group textarea {
		min-height: 400px;
		resize: vertical;
		font-family: monospace;
		line-height: 1.6;
	}

	.checkbox-label {
		display: flex;
		align-items: center;
		gap: 8px;
		cursor: pointer;
	}

	.checkbox-label input {
		width: auto;
	}

	.landing-fields {
		padding: 20px;
		background: #f9fafb;
		border-radius: 8px;
		margin-top: 24px;
	}

	.landing-fields h3 {
		margin: 0 0 16px 0;
		font-size: 16px;
	}

	.upload-btn {
		display: inline-block;
		padding: 8px 16px;
		background: #f5f5f5;
		border: 1px solid #ddd;
		border-radius: 6px;
		cursor: pointer;
		font-size: 14px;
		margin-top: 8px;
	}

	#image-upload {
		display: none;
	}

	.side-section {
		background: #f9fafb;
		padding: 20px;
		border-radius: 8px;
		height: fit-content;
	}

	.loading {
		text-align: center;
		padding: 48px;
		color: #666;
	}
</style>
