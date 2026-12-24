import { z } from '@/shared/lib/zod'

const logEntrySchema = z.object({ index: z.number(), term: z.number(), kind: z.string() })

const nodeSchema = z.object({
  id: z.string(),
  status: z.enum(['running', 'stopped', 'unreachable']),
  role: z.string(),
  lastIndex: z.number(),
  log: z.array(logEntrySchema),
  downSince: z.string().nullable(),
})

const eventSchema = z.object({
  id: z.number(),
  at: z.string(),
  kind: z.enum(['stopped', 'unreachable', 'returned', 'caught_up', 'leaderless', 'elected']),
  nodeId: z.string(),
  term: z.number(),
  count: z.number(),
})

const writerSchema = z.object({
  running: z.boolean(),
  waiting: z.boolean(),
  acknowledged: z.number(),
  lost: z.number(),
  longestMillis: z.number(),
})

export const clusterSchema = z.object({
  clusterId: z.string(),
  leaderId: z.string(),
  term: z.number(),
  commitIndex: z.number(),
  voters: z.number(),
  majority: z.number(),
  nodes: z.array(nodeSchema),
  failover: z
    .object({ from: z.string(), to: z.string(), millis: z.number(), at: z.string() })
    .nullable(),
  events: z.array(eventSchema),
  writer: writerSchema.nullable(),
  canControlNodes: z.boolean(),
})

export type Cluster = z.infer<typeof clusterSchema>
export type ClusterNode = z.infer<typeof nodeSchema>
export type ClusterEvent = z.infer<typeof eventSchema>
export type WriterState = z.infer<typeof writerSchema>
