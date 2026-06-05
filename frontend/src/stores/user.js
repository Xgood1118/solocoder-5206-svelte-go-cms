import { writable } from 'svelte/store';
import { auth } from '$lib/api';

const userData = auth.getUser();

export const user = writable(userData);

export function setUserRole(role) {
	const currentUser = auth.getUser();
	const newUser = { ...currentUser, role };
	auth.setUser(newUser);
	user.set(newUser);
}

export function setUserName(username) {
	const currentUser = auth.getUser();
	const newUser = { ...currentUser, username };
	auth.setUser(newUser);
	user.set(newUser);
}
