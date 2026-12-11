import {
    ConfigService,
    FileExplorerService,
    ShortcutConfigService,
} from '../../bindings/github.com/aikwen/qoda/index.js'

import {
    Service as WorkspaceService,
} from '../../bindings/github.com/aikwen/qoda/internal/workspace/index.js'

let noteRequestID = 0

export function nextNoteRequestID(): number {
    return ++noteRequestID
}

export async function getConfig() {
    return ConfigService.GetConfig()
}

export async function updateConfig(
    name: string,
    value: string,
) {
    return ConfigService.UpdateConfig(
        name,
        value,
    )
}

export async function updateShortcut(
    value: string,
) {
    return ShortcutConfigService.UpdateShortcut(
        value,
    )
}

export async function selectWorkspace() {
    return FileExplorerService.SelectWorkspace()
}

export async function openCardFolder(
    cardId: string,
) {
    return FileExplorerService.OpenCardFolder(
        cardId,
    )
}

export async function getCards() {
    return WorkspaceService.GetCards()
}

export async function searchCards(
    query: string,
) {
    return WorkspaceService.SearchCards(
        query,
    )
}

export async function getCard(
    cardId: string,
) {
    return WorkspaceService.GetCard(
        cardId,
    )
}

export async function getNote(
    cardId: string,
    noteId: string,
    requestID: number,
) {
    return WorkspaceService.GetNote(
        cardId,
        noteId,
        requestID,
    )
}