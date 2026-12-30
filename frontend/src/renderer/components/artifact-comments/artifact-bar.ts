import { createContext, useContext } from "react";

/** `below` is the room under the page, such as for a slide's notes. Unset where the viewer has no bar: the threads then draw a bar of their own. */
export type ArtifactBar = { start: HTMLElement | null; end: HTMLElement | null; below?: HTMLElement | null; setThreads: (shown: boolean) => void };

export const ArtifactBarContext = createContext<ArtifactBar | null>(null);

export function useArtifactBar(): ArtifactBar | null {
	return useContext(ArtifactBarContext);
}
