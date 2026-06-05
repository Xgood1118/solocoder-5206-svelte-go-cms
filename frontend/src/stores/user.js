import { writable } from 'svelte/store';
import { browser } from '$app/environment';
import { auth } from '$lib/api';

const initialUser = {
	id: '',
	username: 'Guest',
	role: 'editor'
};

function createUserStore() {
	const { subscribe, set, update } = writable(initialUser);

	if (browser) {
		const stored = auth.getUser();
		set(stored);
	}

	return {
		subscribe,
		setRole: (role) => {
			if (!browser) return;
			update((currentUser) => {
				const newUser = { ...currentUser, role };
				auth.setUser(newUser);
				return newUser;
			});
		},
		setName: (username) => {
			if (!browser) return;
			update((currentUser) => {
				const newUser = { ...currentUser, username };
				auth.setUser(newUser);
				return newUser;
			});
		},
		init: () => {
			if (browser) {
				const stored = auth.getUser();
				set(stored);
			}
		}
	};
}

export const user = createUserStore();

export function setUserRole(role) {
	user.setRole(role);
}

export function setUserName(username) {
	user.setName(username);
}
