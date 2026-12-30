import type { QueryClient } from "@tanstack/react-query";
import { createContext, useContext } from "react";
import { useUiStore } from "../stores/ui-store";
import { settingsQueryOptions, useSettings } from "./useSettings";

/** Set where the app's own setting is not at hand, as in the window that draws cached previews. */
export const MoreArtifactsContext = createContext<boolean | undefined>(undefined);

/** The More Artifacts preview, a Developer mode switch. Not `needed`, it reads nothing and is off. */
export function useMoreArtifacts(needed = true): boolean {
	const given = useContext(MoreArtifactsContext);
	const developerMode = useUiStore((state) => state.developerMode);
	const { settings } = useSettings(undefined, needed && given === undefined);
	return needed && (given ?? (developerMode && settings?.moreArtifacts === true));
}

/** The same, as last read, outside React. */
export function readMoreArtifacts(queryClient: QueryClient): boolean {
	return useUiStore.getState().developerMode && queryClient.getQueryData<{ moreArtifacts?: boolean }>(settingsQueryOptions().queryKey)?.moreArtifacts === true;
}
