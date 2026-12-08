import { ModelAPIFormat, ModelProviderOwner } from '@/api/contract'

export const API_FORMAT_LABEL: Record<ModelAPIFormat, string> = {
  [ModelAPIFormat.openai_chat_completions]: 'OpenAI chat completions',
  [ModelAPIFormat.anthropic_messages]: 'Anthropic messages',
}

/** Providers and configured models share the owner vocabulary. A platform
 *  one is shared by every organisation and is not this one's to change. */
export const isPlatformOwned = (item: { owner: string }) => item.owner === ModelProviderOwner.MODEL_PROVIDER_OWNER_PLATFORM

export const ownerLabel = (item: { owner: string }) => (isPlatformOwned(item) ? 'Platform' : 'Organisation')
