import type { AgentDraft } from './agent-draft'
import { simpleSchema, type SimpleField } from './simple-schema'

export type AgentTemplate = {
  title: string
  description: string
  draft: Partial<AgentDraft>
  /** An input to try it with. */
  example: Record<string, unknown>
}

const field = (name: string, type: SimpleField['type'], description: string): SimpleField => ({ name, type, required: true, description })

const schemas = (inputs: SimpleField[], outputs: SimpleField[]) => ({
  inputSchemaText: JSON.stringify(simpleSchema(inputs), null, 2),
  outputSchemaText: JSON.stringify(simpleSchema(outputs, false), null, 2),
})

export const AGENT_TEMPLATES: AgentTemplate[] = [
  {
    title: 'Research a topic',
    description: 'Summarize a topic and cite sources. Requires search tools.',
    draft: {
      name: 'researcher',
      description: 'Researches a topic and cites its sources.',
      instructions: 'Research the topic with the tools you have. Cite every source you used.',
      ...schemas([field('topic', 'string', 'What to look into')], [field('summary', 'string', 'The findings'), field('sources', 'list', 'Links used')]),
    },
    example: { topic: 'Durable execution engines' },
  },
  {
    title: 'Triage an issue',
    description: 'Find duplicates and suggest a label. Requires access to your issue tracker.',
    draft: {
      name: 'issue-triager',
      description: 'Suggests one label for an issue.',
      instructions: 'Read the issue, look for duplicates and suggest one label.\nAsk before closing anything.',
      ...schemas([field('issue', 'number', 'Issue number')], [field('label', 'string', 'The label to apply')]),
    },
    example: { issue: 1841 },
  },
  {
    title: 'Review a document',
    description: 'Check a document against your rules. Attach it when you run the saved agent.',
    draft: {
      name: 'document-reviewer',
      description: 'Checks a document against a set of rules.',
      instructions: 'Read the attached document and check it against the rules.',
      ...schemas([field('rules', 'string', 'What to check for')], [field('passed', 'boolean', 'Whether it meets every rule'), field('problems', 'list', 'What is wrong')]),
    },
    example: { rules: 'Every price has a currency.' },
  },
]
