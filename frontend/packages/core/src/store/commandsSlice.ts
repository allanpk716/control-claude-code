import type { StateCreator } from 'zustand'
import type { CommandOutputPayload, CommandStartPayload, WSMessage } from '../types/messages'

/**
 * RunningCommand represents a currently executing shell command.
 */
export interface RunningCommand {
  id: string
  command: string
  output: string
  startedAt: number
}

/**
 * CompletedCommand represents a finished shell command.
 */
export interface CompletedCommand {
  id: string
  command: string
  output: string
  exitCode: number
  startedAt: number
  completedAt: number
}

export interface CommandsStateData {
  runningCommands: RunningCommand[]
  completedCommands: CompletedCommand[]
}

export interface CommandsActions {
  startCommand: (id: string, command: string) => void
  appendCommandOutput: (id: string, output: CommandOutputPayload) => void
  completeCommand: (id: string, exitCode: number) => void
  terminateCommand: (id: string) => void
  clearCommands: () => void
  reset: () => void
}

export type CommandsSlice = CommandsStateData & CommandsActions

export const initialCommandsState: CommandsStateData = {
  runningCommands: [],
  completedCommands: [],
}

export const createCommandsSlice: StateCreator<
  CommandsSlice,
  [],
  [],
  CommandsSlice
> = (set) => ({
  ...initialCommandsState,

  startCommand: (id, command) =>
    set((state) => ({
      ...state,
      runningCommands: [
        ...state.runningCommands,
        {
          id,
          command,
          output: '',
          startedAt: Date.now(),
        },
      ],
    })),

  appendCommandOutput: (id, payload) =>
    set((state) => ({
      ...state,
      runningCommands: state.runningCommands.map((cmd) =>
        cmd.id === id
          ? { ...cmd, output: cmd.output + payload.output }
          : cmd
      ),
    })),

  completeCommand: (id, exitCode) =>
    set((state) => {
      const command = state.runningCommands.find((cmd) => cmd.id === id)
      if (!command) return state

      return {
        ...state,
        runningCommands: state.runningCommands.filter((cmd) => cmd.id !== id),
        completedCommands: [
          ...state.completedCommands,
          {
            ...command,
            exitCode,
            completedAt: Date.now(),
          },
        ],
      }
    }),

  terminateCommand: (id) =>
    set((state) => ({
      ...state,
      runningCommands: state.runningCommands.filter((cmd) => cmd.id !== id),
    })),

  clearCommands: () =>
    set((state) => ({
      ...state,
      completedCommands: [],
    })),

  reset: () => set(initialCommandsState),
})

/**
 * Helper to extract command start payload from WSMessage
 */
export function wsMessageToCommandStart(wsMessage: WSMessage): CommandStartPayload | null {
  if (wsMessage.type !== 'command_start') return null
  return wsMessage.payload as CommandStartPayload
}

/**
 * Helper to extract command output payload from WSMessage
 */
export function wsMessageToCommandOutput(wsMessage: WSMessage): CommandOutputPayload | null {
  if (wsMessage.type !== 'command_output') return null
  return wsMessage.payload as CommandOutputPayload
}
