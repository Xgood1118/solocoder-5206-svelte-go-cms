const API_BASE = '/api/v1';

async function request(url, options = {}) {
	const headers = {
		'Content-Type': 'application/json',
		'X-User-ID': localStorage.getItem('userId') || '',
		'X-Username': localStorage.getItem('username') || '',
		'X-User-Role': localStorage.getItem('userRole') || 'editor'
	};

	const response = await fetch(`${API_BASE}${url}`, {
		...options,
		headers: { ...headers, ...options.headers }
	});

	if (!response.ok) {
		const error = await response.json().catch(() => ({ error: 'Request failed' }));
		throw new Error(error.error || 'Request failed');
	}

	return response.json();
}

export const contents = {
	getAll: (params = {}) => {
		const query = new URLSearchParams(params).toString();
		return request(`/contents${query ? '?' + query : ''}`);
	},
	get: (id) => request(`/contents/${id}`),
	create: (data) => request('/contents', { method: 'POST', body: JSON.stringify(data) }),
	update: (id, data) => request(`/contents/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	publish: (id) => request(`/contents/${id}/publish`, { method: 'POST' }),
	delete: (id) => request(`/contents/${id}`, { method: 'DELETE' }),
	restore: (id) => request(`/contents/${id}/restore`, { method: 'POST' }),
	permanentDelete: (id) => request(`/contents/${id}/permanent`, { method: 'DELETE' }),
	batch: (data) => request('/contents/batch', { method: 'POST', body: JSON.stringify(data) })
};

export const versions = {
	getAll: (contentId) => request(`/versions/${contentId}`),
	get: (versionId) => request(`/versions/version/${versionId}`),
	switch: (contentId, versionId) =>
		request(`/versions/${contentId}/switch`, {
			method: 'POST',
			body: JSON.stringify({ versionId })
		})
};

export const categories = {
	getAll: (flat = false) => request(`/categories${flat ? '?flat=true' : ''}`),
	get: (id) => request(`/categories/${id}`),
	getContents: (id) => request(`/categories/${id}/contents`),
	create: (data) => request('/categories', { method: 'POST', body: JSON.stringify(data) }),
	update: (id, data) => request(`/categories/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
	delete: (id) => request(`/categories/${id}`, { method: 'DELETE' }),
	merge: (sourceId, targetId) =>
		request('/categories/merge', {
			method: 'POST',
			body: JSON.stringify({ sourceCategoryId: sourceId, targetCategoryId: targetId })
		})
};

export const permissions = {
	getAll: (contentId) => request(`/permissions${contentId ? '?contentId=' + contentId : ''}`),
	set: (data) => request('/permissions', { method: 'POST', body: JSON.stringify(data) }),
	delete: (userId, contentId) =>
		request(`/permissions?userId=${userId}&contentId=${contentId}`, { method: 'DELETE' })
};

export const comments = {
	getAll: (contentId) => request(`/contents/${contentId}/comments`),
	create: (contentId, data) =>
		request(`/contents/${contentId}/comments`, { method: 'POST', body: JSON.stringify(data) }),
	approve: (commentId) => request(`/contents/comments/${commentId}/approve`, { method: 'POST' }),
	delete: (commentId) => request(`/contents/comments/${commentId}`, { method: 'DELETE' }),
	like: (commentId) => request(`/contents/comments/${commentId}/like`, { method: 'POST' }),
	getPending: () => request('/comments/pending')
};

export const upload = {
	image: async (file) => {
		const formData = new FormData();
		formData.append('image', file);

		const response = await fetch(`${API_BASE}/upload/image`, {
			method: 'POST',
			headers: {
				'X-User-ID': localStorage.getItem('userId') || '',
				'X-Username': localStorage.getItem('username') || '',
				'X-User-Role': localStorage.getItem('userRole') || 'editor'
			},
			body: formData
		});

		if (!response.ok) {
			throw new Error('Upload failed');
		}

		return response.json();
	}
};

export const auth = {
	setUser: (user) => {
		localStorage.setItem('userId', user.id);
		localStorage.setItem('username', user.username);
		localStorage.setItem('userRole', user.role);
	},
	getUser: () => ({
		id: localStorage.getItem('userId') || 'user-' + Math.random().toString(36).substr(2, 9),
		username: localStorage.getItem('username') || 'Guest',
		role: localStorage.getItem('userRole') || 'editor'
	}),
	logout: () => {
		localStorage.removeItem('userId');
		localStorage.removeItem('username');
		localStorage.removeItem('userRole');
	}
};
