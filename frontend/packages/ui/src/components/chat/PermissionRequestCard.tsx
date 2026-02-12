import { useState, useCallback } from 'react'
import { ConfirmDialog } from '../dialogs/ConfirmDialog'
import type { PermissionRequest } from '@control-claude-code/core'

export interface PermissionRequestCardProps {
  request: PermissionRequest
  queueCount: number
  onApprove: (toolUseId: string) => void
  onReject: (toolUseId: string) => void
}

const riskConfig = {
  low: {
    borderColor: 'border-green-500 dark:border-green-400',
    bgColor: 'bg-green-50 dark:bg-green-900/20',
    textColor: 'text-green-500',
    badgeBg: 'bg-green-100 dark:bg-green-900/50',
    badgeText: 'text-green-700 dark:text-green-300',
    label: 'Low Risk',
  },
  medium: {
    borderColor: 'border-yellow-500 dark:border-yellow-400',
    bgColor: 'bg-yellow-50 dark:bg-yellow-900/20',
    textColor: 'text-yellow-500',
    badgeBg: 'bg-yellow-100 dark:bg-yellow-900/50',
    badgeText: 'text-yellow-700 dark:text-yellow-300',
    label: 'Medium Risk',
  },
  high: {
    borderColor: 'border-red-500 dark:border-red-400',
    bgColor: 'bg-red-50 dark:bg-red-900/20',
    textColor: 'text-red-500',
    badgeBg: 'bg-red-100 dark:bg-red-900/50',
    badgeText: 'text-red-700 dark:text-red-300',
    label: 'High Risk',
  },
}

const toolRiskMap: Record<string, 'low' | 'medium' | 'high'> = {
  Read: 'low',
  Glob: 'low',
  Grep: 'low',
  LS: 'low',
  Write: 'medium',
  Edit: 'medium',
  Bash: 'high',
  WebFetch: 'medium',
  WebSearch: 'low',
}

function ShieldIcon({ className }: { className?: string }) {
  return (
    <svg className={className} fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
      <path strokeLinecap="round" strokeLinejoin="round"
        d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
    </svg>
  )
}

export function PermissionRequestCard({
  request,
  queueCount,
  onApprove,
  onReject,
}: PermissionRequestCardProps) {
  const [showRejectConfirm, setShowRejectConfirm] = useState(false)

  const riskLevel = toolRiskMap[request.tool] ?? 'medium'
  const risk = riskConfig[riskLevel]
  const target = extractTarget(request.tool, request.input)

  const handleApprove = useCallback(() => {
    onApprove(request.toolUseId)
  }, [onApprove, request.toolUseId])

  const handleRejectClick = useCallback(() => {
    setShowRejectConfirm(true)
  }, [])

  const handleRejectConfirm = useCallback(() => {
    setShowRejectConfirm(false)
    onReject(request.toolUseId)
  }, [onReject, request.toolUseId])

  return (
    <>
      <div
        className={`animate-in fade-in slide-in-from-bottom-4 duration-300
                    border-l-4 ${risk.borderColor} ${risk.bgColor}
                    rounded-lg p-4 m-4 shadow-sm`}
      >
        <div className="flex items-center gap-2 mb-2">
          <ShieldIcon className={`w-5 h-5 ${risk.textColor}`} />
          <span className="font-medium text-gray-900 dark:text-gray-100">
            Permission Request
          </span>
          <span
            className={`ml-auto text-xs px-2 py-0.5 rounded-full ${risk.badgeBg} ${risk.badgeText}`}
          >
            {risk.label}
          </span>
        </div>

        <div className="text-sm space-y-1">
          <div className="flex items-center gap-2">
            <span className="text-gray-500 dark:text-gray-400">Tool:</span>
            <code className="px-1.5 py-0.5 bg-gray-100 dark:bg-gray-800 rounded text-gray-900 dark:text-gray-100">
              {request.tool}
            </code>
          </div>
          {target && (
            <div className="flex items-start gap-2">
              <span className="text-gray-500 dark:text-gray-400 shrink-0">Target:</span>
              <code className="px-1.5 py-0.5 bg-gray-100 dark:bg-gray-800 rounded text-gray-900 dark:text-gray-100 break-all text-xs">
                {target}
              </code>
            </div>
          )}
        </div>

        <div className="flex items-center justify-between mt-4">
          {queueCount > 0 && (
            <span className="text-xs text-gray-500 dark:text-gray-400">
              {queueCount} more request{queueCount > 1 ? 's' : ''} waiting
            </span>
          )}

          <div className="flex gap-2 ml-auto">
            <button
              onClick={handleRejectClick}
              className="px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300
                         bg-white dark:bg-gray-800 border border-gray-300 dark:border-gray-600
                         rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700
                         transition-colors focus:outline-none focus:ring-2 focus:ring-gray-500"
            >
              Reject
            </button>
            <button
              onClick={handleApprove}
              className="px-3 py-1.5 text-sm font-medium text-white
                         bg-blue-600 hover:bg-blue-700
                         rounded-lg transition-colors focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              Approve
            </button>
          </div>
        </div>
      </div>

      {showRejectConfirm && (
        <ConfirmDialog
          title="Reject Permission?"
          message="Rejecting may prevent Claude from completing the task. Claude will try an alternative approach if available."
          confirmLabel="Reject"
          cancelLabel="Cancel"
          onConfirm={handleRejectConfirm}
          onCancel={() => setShowRejectConfirm(false)}
          variant="warning"
        />
      )}
    </>
  )
}

function extractTarget(tool: string, input: unknown): string | null {
  if (!input || typeof input !== 'object') return null
  const inp = input as Record<string, unknown>

  switch (tool) {
    case 'Read':
    case 'Write':
    case 'Edit':
      return (inp.file_path as string) ?? null
    case 'Bash':
      return (inp.command as string) ?? null
    case 'Glob':
    case 'Grep':
    case 'LS':
      return (inp.path as string) ?? null
    case 'WebFetch':
      return (inp.url as string) ?? null
    default:
      return null
  }
}
