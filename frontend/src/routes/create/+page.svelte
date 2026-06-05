<script>
	import { onMount } from 'svelte';
	import { browser } from '$app/environment';
	import { contents, categories, upload } from '$lib/api';
	import { fade } from 'svelte/transition';
	import { goto } from '$app/navigation';

	let title = '';
	let slug = '';
	let type = 'article';
	let categoryId = '';
	let body = '';
	let isPinned = false;
	let scheduledAt = '';
	let categoryList = [];
	let status = 'draft';
	
	let landingBannerUrl = '';
	let landingCtaText = '';
	let landingCtaLink = '';
	let landingAbTestGroup = '';

	let loading = false;
	let mounted = false;

	async function loadCategories() {
		if (!mounted) return;
		categoryList = await categories.getAll(true);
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
				slug: slug || title.toLowerCase().replace(/\s+/g, '-'),
				type,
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

			const result = await contents.create(data);
			alert('创建成功！');
			goto(`/edit/${result.id}`);
		} catch (err) {
			alert('创建失败: ' + err.message);
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		mounted = true;
		loadCategories();
	});
</script>

<div class="create-page" in:fade>
	<h1>新建内容</h1>

	<form class="editor-form" on:submit|preventDefault={handleSubmit}>
		<div class="form-grid">
			<div class="main-section">
				<div class="form-group">
					<label>标题</label>
					<input type="text" bind:value={title} placeholder="输入标题" />
				</div>

				<div class="form-group">
					<label>Slug (留空自动生成)</label>
					<input type="text" bind:value={slug} placeholder="url-friendly-title" />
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
					<select bind:value={type}>
						<option value="article">文章</option>
						<option value="landing">落地页</option>
					</select>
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
						<option value="review">提交审核</option>
					</select>
				</div>

				<div class="form-group">
					<label class="checkbox-label">
						<input type="checkbox" bind:checked={isPinned} />
						置顶
					</label>
				</div>

				<div class="form-group">
					<label>定时发布时间 (留空立即发布)</label>
					<input type="datetime-local" bind:value={scheduledAt} />
				</div>

				<button type="submit" class="btn btn-primary" disabled={loading}>
					{loading ? '保存中...' : '创建内容'}
				</button>
			</div>
		</div>
	</form>
</div>

<style>
	.create-page {
		max-width: 1200px;
		margin: 0 auto;
	}

	h1 {
		margin-bottom: 24px;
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

	.btn {
		width: 100%;
		padding: 12px;
		border: none;
		border-radius: 6px;
		cursor: pointer;
		font-size: 14px;
		font-weight: 500;
	}

	.btn-primary {
		background: #1976d2;
		color: white;
	}

	.btn-primary:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.side-section {
		background: #f9fafb;
		padding: 20px;
		border-radius: 8px;
		height: fit-content;
	}
</style>
