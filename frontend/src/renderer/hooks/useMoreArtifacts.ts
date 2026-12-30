import type { QueryClient } from "@tanstack/react-query";
import { useUiStore } from "../stores/ui-store";
import { settingsQueryKey, useSettings, type Settings } from "./useSettings";

/** The More Artifacts preview, a Developer mode switch. */
export function useMoreArtifacts(): boolean {
	const developerMode = useUiStore((state) => state.developerMode);
	const { settings } = useSettings();
	return developerMode && settings?.moreArtifacts === true;
}

/** The same answer outside a component, from the settings already read. */
export function moreArtifactsOn(queryClient: QueryClient): boolean {
	return useUiStore.getState().developerMode && queryClient.getQueryData<Settings>(settingsQueryKey)?.moreArtifacts === true;
}
