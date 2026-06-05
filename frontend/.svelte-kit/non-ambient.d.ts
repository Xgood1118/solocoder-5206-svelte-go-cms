
// this file is generated — do not edit it


declare module "svelte/elements" {
	export interface HTMLAttributes<T> {
		'data-sveltekit-keepfocus'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-noscroll'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-preload-code'?:
			| true
			| ''
			| 'eager'
			| 'viewport'
			| 'hover'
			| 'tap'
			| 'off'
			| undefined
			| null;
		'data-sveltekit-preload-data'?: true | '' | 'hover' | 'tap' | 'off' | undefined | null;
		'data-sveltekit-reload'?: true | '' | 'off' | undefined | null;
		'data-sveltekit-replacestate'?: true | '' | 'off' | undefined | null;
	}
}

export {};


declare module "$app/types" {
	type MatcherParam<M> = M extends (param : string) => param is (infer U extends string) ? U : string;

	export interface AppTypes {
		RouteId(): "/" | "/categories" | "/content" | "/content/[id]" | "/create" | "/edit" | "/edit/[id]" | "/review" | "/trash";
		RouteParams(): {
			"/content/[id]": { id: string };
			"/edit/[id]": { id: string }
		};
		LayoutParams(): {
			"/": { id?: string | undefined };
			"/categories": Record<string, never>;
			"/content": { id?: string | undefined };
			"/content/[id]": { id: string };
			"/create": Record<string, never>;
			"/edit": { id?: string | undefined };
			"/edit/[id]": { id: string };
			"/review": Record<string, never>;
			"/trash": Record<string, never>
		};
		Pathname(): "/" | "/categories" | `/content/${string}` & {} | "/create" | `/edit/${string}` & {} | "/review" | "/trash";
		ResolvedPathname(): `${"" | `/${string}`}${ReturnType<AppTypes['Pathname']>}`;
		Asset(): string & {};
	}
}