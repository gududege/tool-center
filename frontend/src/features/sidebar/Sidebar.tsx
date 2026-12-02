import { useEffect, useState } from 'react'
import { ChevronDown, ChevronRight, Package, RotateCw } from 'lucide-react'
import { usePluginStore } from '../../stores/pluginStore'
import { usePluginsManagerStore } from '../../stores/pluginsManagerStore'
import { useTabStore } from '../../stores/tabStore'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { useT } from '../../contexts/TranslationContext'
import type { MenuNode, PluginSummaryDto } from '../../types'

export function buildMenuTree(plugins: PluginSummaryDto[], lang: string = 'en'): MenuNode[] {
  const root: MenuNode[] = []
  const map = new Map<string, MenuNode>()

  for (const plugin of plugins) {
    const groups = lang === 'zh' && plugin.navigation.group_cn?.length
      ? plugin.navigation.group_cn
      : plugin.navigation.group
    const pluginName = lang === 'zh' && plugin.name_cn ? plugin.name_cn : plugin.name

    if (!groups || groups.length === 0) {
      root.push({
        id: `plugin-${plugin.id}`,
        name: pluginName,
        children: [],
        pluginId: plugin.id,
      })
      continue
    }

    let currentLevel = root
    for (let i = 0; i < groups.length; i++) {
      const groupName = groups[i]
      const pathKey = groups.slice(0, i + 1).join('/')
      let node = map.get(pathKey)

      if (!node) {
        node = {
          id: `group-${pathKey}`,
          name: groupName,
          children: [],
        }
        map.set(pathKey, node)
        currentLevel.push(node)
      }
      currentLevel = node.children
    }

    // Leaf node: plugin
    currentLevel.push({
      id: `plugin-${plugin.id}`,
      name: pluginName,
      children: [],
      pluginId: plugin.id,
    })
  }

  return sortByName(root, lang)
}

function sortByName(nodes: MenuNode[], lang: string): MenuNode[] {
  const sorted = [...nodes].sort((a, b) =>
    a.name.localeCompare(b.name, lang),
  )
  for (const node of sorted) {
    if (node.children.length > 0) {
      node.children = sortByName(node.children, lang)
    }
  }
  return sorted
}

interface TreeNodeProps {
  node: MenuNode
  depth: number
  onSelect: (pluginId: string) => void
}

function TreeNode({ node, depth, onSelect }: TreeNodeProps) {
  const [expanded, setExpanded] = useState(true)
  const hasChildren = node.children.length > 0

  const handleClick = () => {
    if (node.pluginId) {
      onSelect(node.pluginId)
    } else {
      setExpanded(!expanded)
    }
  }

  return (
    <div>
      <button
        className={cn(
          'flex w-full items-center gap-1.5 px-2.5 py-1.5 text-left text-sm transition-colors outline-none',
          'hover:bg-primary/10 hover:text-foreground focus-visible:bg-primary/10 focus-visible:ring-2 focus-visible:ring-ring/50',
        )}
        style={{ paddingLeft: `${10 + depth * 16}px` }}
        onClick={handleClick}
      >
        {hasChildren && (
          expanded ? (
            <ChevronDown aria-hidden className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          ) : (
            <ChevronRight aria-hidden className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          )
        )}
        <span className={cn(node.pluginId ? 'font-normal' : 'font-medium text-muted-foreground')}>
          {node.name}
        </span>
      </button>
      {hasChildren && expanded && (
        <div>
          {node.children.map((child) => (
            <TreeNode
              key={child.id}
              node={child}
              depth={depth + 1}
              onSelect={onSelect}
            />
          ))}
        </div>
      )}
    </div>
  )
}

export function Sidebar() {
  const { t, lang } = useT()
  const { plugins } = usePluginStore()
  const { reloadPlugins } = usePluginStore()
  const { addTab } = useTabStore()
  const [menuTree, setMenuTree] = useState<MenuNode[]>([])

  useEffect(() => {
    usePluginStore.getState().fetchPlugins()
  }, [])

  useEffect(() => {
    setMenuTree(buildMenuTree(plugins, lang))
  }, [plugins, lang])

  const handlePluginSelect = (pluginId: string) => {
    const plugin = plugins.find((p) => p.id === pluginId)
    if (!plugin) return

    // Every click opens a new form tab (default name `<pluginId>_<n>`, unique); the tab store
    // assigns the id and name.
    addTab(plugin.id)
  }

  return (
    <div className="flex h-full flex-col bg-sidebar text-sidebar-foreground">
      <div className="flex items-center justify-between border-b border-border px-3.5 py-2.5">
        <span className="text-xs font-semibold uppercase text-muted-foreground">{t('sidebar.title')}</span>
        <Button
          variant="ghost"
          size="icon"
          className="text-muted-foreground"
          onClick={() => reloadPlugins()}
          title={t('sidebar.reload')}
          aria-label={t('sidebar.reload')}
        >
          <RotateCw aria-hidden />
        </Button>
      </div>
      <ScrollArea className="flex-1">
        {menuTree.length === 0 ? (
          <div className="p-6 text-center text-sm text-muted-foreground">
            {t('sidebar.no_plugins')}
          </div>
        ) : (
          menuTree.map((node) => (
            <TreeNode
              key={node.id}
              node={node}
              depth={0}
              onSelect={handlePluginSelect}
            />
          ))
        )}
      </ScrollArea>
      <div className="border-t border-border p-2">
        <Button
          variant="ghost"
          size="sm"
          className="w-full justify-start gap-2 text-muted-foreground"
          onClick={() => usePluginsManagerStore.getState().setOpen(true)}
          title={t('plugins_manager.title', 'Plugins Manager')}
        >
          <Package aria-hidden />
          <span className="truncate">{t('plugins_manager.title', 'Plugins Manager')}</span>
        </Button>
      </div>
    </div>
  )
}
