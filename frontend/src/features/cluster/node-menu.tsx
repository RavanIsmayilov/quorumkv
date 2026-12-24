import { Menu } from '@base-ui/react/menu'
import type { ReactElement, ReactNode } from 'react'
import { popupClass, popupItemClass } from '@/shared/ui/popup'
import { type NodeAction, useNodeAction } from './api'
import type { Cluster, ClusterNode } from './schema'
import { isRunning } from './selectors'

interface Choice {
  action: NodeAction
  label: string
}

export function choicesFor(node: ClusterNode, cluster: Cluster): Choice[] {
  if (!isRunning(node)) return cluster.canControlNodes ? [{ action: 'start', label: 'Start' }] : []
  const choices: Choice[] = []
  if (cluster.leaderId && node.role === 'follower') {
    choices.push({ action: 'lead', label: 'Make it the leader' })
  }
  if (cluster.canControlNodes) choices.push({ action: 'stop', label: 'Stop' })
  return choices
}

interface NodeMenuProps {
  node: ClusterNode
  cluster: Cluster
  trigger: ReactElement
  children: ReactNode
}

export function NodeMenu({ node, cluster, trigger, children }: NodeMenuProps) {
  const { mutate } = useNodeAction()
  const choices = choicesFor(node, cluster)
  return (
    <Menu.Root modal={false}>
      <Menu.Trigger render={trigger} disabled={choices.length === 0}>
        {children}
      </Menu.Trigger>
      <Menu.Portal>
        <Menu.Positioner sideOffset={8} className="z-50">
          <Menu.Popup className={popupClass}>
            {choices.map(({ action, label }) => (
              <Menu.Item
                key={action}
                className={popupItemClass}
                onClick={() => mutate({ nodeId: node.id, action })}
              >
                {label}
              </Menu.Item>
            ))}
          </Menu.Popup>
        </Menu.Positioner>
      </Menu.Portal>
    </Menu.Root>
  )
}
