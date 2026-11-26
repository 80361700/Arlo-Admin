import type { InstanceDetail } from '@/api/modules/flow'

export type FlowNodeRunState = 'done' | 'active' | 'pending'

/**
 * 从详情时间线 + 实例状态推导流程图节点运行态。
 * 覆盖：条件/并行/包容空支、汇合后下游、主链结束节点；避免把未走到的支路误标绿。
 */
export function buildNodeRunStates(detail: InstanceDetail | null | undefined): Record<string, FlowNodeRunState> {
  const map: Record<string, FlowNodeRunState> = {}
  if (!detail) return map

  const state = Number(detail.instanceState)
  const approved = state === 1

  for (const t of detail.timeline || []) {
    const key = t.nodeKey
    if (!key) continue
    if (Number(t.actorState) === 0) map[key] = 'active'
    else if (map[key] !== 'active') map[key] = 'done'
  }

  if (detail.currentNodeKey) {
    // 进行中：当前节点执行中；已结束：当前节点算已执行
    map[detail.currentNodeKey] = state === 0 || state === -1 ? 'active' : 'done'
  }

  const root = resolveRoot(detail.modelContent)
  if (!root) return map

  const startKey = root.nodeKey
  if (startKey && !map[startKey]) map[startKey] = 'done'

  // 仅「已通过」才标主链结束：沿 childNode 主脊梁，不钻进未走条件支路，避免误标
  if (approved) markSpineEnds(root, map)

  // 自底向上推导网关支路着色（依赖上面先标好的结束/时间线）
  markReachedBranches(root, map)

  return map
}

function resolveRoot(modelContent: Record<string, any> | undefined | null): any | null {
  if (!modelContent || typeof modelContent !== 'object') return null
  return (modelContent as any).nodeConfig || modelContent
}

function isVisited(key: string | undefined, map: Record<string, FlowNodeRunState>): boolean {
  if (!key) return false
  const s = map[key]
  return s === 'done' || s === 'active'
}

function subtreeHasVisited(node: any, map: Record<string, FlowNodeRunState>): boolean {
  if (!node) return false
  if (isVisited(node.nodeKey, map)) return true
  if (node.childNode && subtreeHasVisited(node.childNode, map)) return true
  for (const list of [node.conditionNodes, node.parallelNodes, node.inclusiveNodes, node.routeNodes]) {
    if (!Array.isArray(list)) continue
    for (const b of list) {
      if (subtreeHasVisited(b, map)) return true
    }
  }
  return false
}

function subtreeHasActive(node: any, map: Record<string, FlowNodeRunState>): boolean {
  if (!node) return false
  if (map[node.nodeKey] === 'active') return true
  if (node.childNode && subtreeHasActive(node.childNode, map)) return true
  for (const list of [node.conditionNodes, node.parallelNodes, node.inclusiveNodes, node.routeNodes]) {
    if (!Array.isArray(list)) continue
    for (const b of list) {
      if (subtreeHasActive(b, map)) return true
    }
  }
  return false
}

function markDone(key: string | undefined, map: Record<string, FlowNodeRunState>) {
  if (!key || map[key] === 'active') return
  map[key] = 'done'
}

function markActive(key: string | undefined, map: Record<string, FlowNodeRunState>) {
  if (!key) return
  map[key] = 'active'
}

function isDefaultConditionBranch(b: any): boolean {
  if (!b) return false
  if (String(b.nodeName || '').includes('默认')) return true
  if (String(b.nodeKey || '').endsWith('default')) return true
  const list = b.conditionList
  return !Array.isArray(list) || list.length === 0
}

/** 主脊梁（只跟 childNode）上的结束节点 —— 网关汇合后的结束，不含支路内部 */
function markSpineEnds(node: any, map: Record<string, FlowNodeRunState>) {
  let n = node
  while (n) {
    if (Number(n.type) === -1 && n.nodeKey) markDone(n.nodeKey, map)
    n = n.childNode
  }
}

function pickDefaultBranch(branches: any[]): any | undefined {
  return (
    branches.find((b) => String(b?.nodeName || '') === '默认条件') ||
    branches.find((b) => isDefaultConditionBranch(b)) ||
    branches[branches.length - 1]
  )
}

function markReachedBranches(node: any, map: Record<string, FlowNodeRunState>) {
  if (!node) return

  // 先深入，保证用「汇合后下游」判断时内层已着色
  if (node.childNode) markReachedBranches(node.childNode, map)
  for (const list of [node.conditionNodes, node.parallelNodes, node.inclusiveNodes, node.routeNodes]) {
    if (!Array.isArray(list)) continue
    for (const b of list) {
      if (b?.childNode) markReachedBranches(b.childNode, map)
      markReachedBranches(b, map)
    }
  }

  const afterVisited = !!(node.childNode && subtreeHasVisited(node.childNode, map))

  // —— 条件（排他）：只标走过的支；全空靠汇合后下游 → 默认条件 ——
  if (Array.isArray(node.conditionNodes) && node.conditionNodes.length) {
    let any = false
    for (const branch of node.conditionNodes) {
      if (!branch?.nodeKey) continue
      if (subtreeHasActive(branch, map)) {
        markActive(branch.nodeKey, map)
        any = true
      } else if (subtreeHasVisited(branch, map)) {
        markDone(branch.nodeKey, map)
        any = true
      }
    }
    if (afterVisited && !any) {
      markDone(pickDefaultBranch(node.conditionNodes)?.nodeKey, map)
      any = true
    }
    if (afterVisited || any) markDone(node.nodeKey, map)
  }

  // —— 并行：进过网关则全部支路着色（空支也算走完）——
  if (Array.isArray(node.parallelNodes) && node.parallelNodes.length) {
    const any = node.parallelNodes.some((b: any) => subtreeHasVisited(b, map))
    if (afterVisited || any) {
      for (const branch of node.parallelNodes) {
        if (!branch?.nodeKey) continue
        if (subtreeHasActive(branch, map)) markActive(branch.nodeKey, map)
        else markDone(branch.nodeKey, map)
      }
      if (node.parallelNodes.some((b: any) => map[b?.nodeKey] === 'active')) markActive(node.nodeKey, map)
      else markDone(node.nodeKey, map)
    }
  }

  // —— 包容：标有办理的支；全空汇合 → 默认；有办理后不再把未命中空支标绿 ——
  if (Array.isArray(node.inclusiveNodes) && node.inclusiveNodes.length) {
    let any = false
    for (const branch of node.inclusiveNodes) {
      if (!branch?.nodeKey) continue
      if (subtreeHasActive(branch, map)) {
        markActive(branch.nodeKey, map)
        any = true
      } else if (subtreeHasVisited(branch, map)) {
        markDone(branch.nodeKey, map)
        any = true
      }
    }
    if (afterVisited && !any) {
      markDone(pickDefaultBranch(node.inclusiveNodes)?.nodeKey, map)
      any = true
    }
    if (afterVisited || any) markDone(node.nodeKey, map)
  }
}
