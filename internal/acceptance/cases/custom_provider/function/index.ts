import { McpTool } from '@metorial/mcp';
import { createMcpServer } from '@metorial/mcp-server';
import z from 'zod';

let add = McpTool.create('add', { description: 'Adds two numbers.' })
  .input(z.object({ a: z.number(), b: z.number() }))
  .output(z.object({ result: z.number() }))
  .handle(async input => ({ result: input.a + input.b }));

export let server = createMcpServer({ name: 'Acceptance', version: '1.0.0', tools: [add] });

export default server;
