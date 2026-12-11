import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import {
  createConfiguredModel, listAllConfiguredModels, retireConfiguredModel, updateConfiguredModelPricing, type ConfiguredModel,
  type CreateConfiguredModelRequest, type ModelPricing,
} from '@/api/configured-models'
import { createModelProvider, listAllModelProviders, renameModelProvider, retireModelProvider, rotateModelProviderApiKey, type ModelProvider } from '@/api/model-providers'
import { toNewModelProvider, type ModelProviderDraft } from '@/calc/model-provider-draft'
import { awaitingProviderChecks } from '@/calc/resource-condition'
import { unlessForbidden } from '@/api/refusals'
import { EmptyState, PageHeader, useConfirm } from '@/components/branded'
import { ConfiguredModelDialog } from '@/components/model-providers/configured-model-dialog'
import { ConfiguredModelList } from '@/components/model-providers/configured-model-list'
import { isPlatformOwned } from '@/components/model-providers/labels'
import { ModelProviderDialog } from '@/components/model-providers/model-provider-dialog'
import { ModelProviderList, type ListStatus } from '@/components/model-providers/model-provider-list'
import { PricingDialog } from '@/components/model-providers/pricing-dialog'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { toast } from '@/components/ui/use-toast'

const PROVIDERS_TAB = 'providers'
const MODELS_TAB = 'models'

// `null` is closed, `'new'` is creating, a provider is editing that one.
type ProviderTarget = null | 'new' | ModelProvider

// The gateway takes a provider, and the platform checks its key, within seconds of it being saved.
const PROVIDER_REFRESH_MS = 2000
const PROVIDER_REFRESH_LIMIT = 15

const failureMessage = (error: unknown, fallback: string) => (error instanceof Error ? error.message : fallback)

export function ModelProvidersPage() {
  const confirm = useConfirm()
  const [searchParams, setSearchParams] = useSearchParams()
  const tab = searchParams.get('tab') === MODELS_TAB ? MODELS_TAB : PROVIDERS_TAB
  const [status, setStatus] = useState<ListStatus>('loading')
  // Null when this account may not list model providers; configured models still show.
  const [providers, setProviders] = useState<ModelProvider[] | null>([])
  const [models, setModels] = useState<ConfiguredModel[]>([])
  const [providerTarget, setProviderTarget] = useState<ProviderTarget>(null)
  const [creatingModel, setCreatingModel] = useState(false)
  const [pricingTarget, setPricingTarget] = useState<ConfiguredModel | null>(null)
  const [providerRefreshes, setProviderRefreshes] = useState(0)

  const reload = useCallback(() => {
    setStatus('loading')
    setProviderRefreshes(0)
    Promise.all([unlessForbidden(listAllModelProviders()), listAllConfiguredModels()]).then(
      ([providerList, modelList]) => {
        setProviders(providerList)
        setModels(modelList)
        setStatus('ready')
      },
      () => setStatus('error'),
    )
  }, [])

  // `OrganisationGate` remounts this page when the organisation changes.
  useEffect(reload, [reload])

  const awaitingChecks = providers !== null && awaitingProviderChecks(providers)

  useEffect(() => {
    if (!awaitingChecks || providerRefreshes >= PROVIDER_REFRESH_LIMIT) return
    let current = true
    const timer = window.setTimeout(() => {
      void unlessForbidden(listAllModelProviders()).then(
        (providerList) => {
          if (!current) return
          setProviders(providerList)
          setProviderRefreshes((count) => count + 1)
        },
        () => current && setProviderRefreshes(PROVIDER_REFRESH_LIMIT),
      )
    }, PROVIDER_REFRESH_MS)
    return () => {
      current = false
      window.clearTimeout(timer)
    }
  }, [awaitingChecks, providerRefreshes])

  async function submitProvider(draft: ModelProviderDraft) {
    if (providerTarget === 'new') {
      await createModelProvider(toNewModelProvider(draft))
      toast({ title: `Created ${draft.name.trim()}`, variant: 'success' })
    } else if (providerTarget) {
      const name = draft.name.trim()
      const renaming = name !== providerTarget.name
      // The dialog stays open on a refusal; the renamed target makes its retry send only the key.
      if (renaming) setProviderTarget(await renameModelProvider(providerTarget.id, name))
      if (draft.apiKey) {
        try {
          await rotateModelProviderApiKey(providerTarget.id, draft.apiKey)
        } catch (error) {
          if (!renaming) throw error
          reload()
          throw new Error(`Renamed to ${name}, but the API key was not replaced. ${failureMessage(error, 'Try again.')}`)
        }
      }
      toast({ title: draft.apiKey ? `Saved ${draft.name.trim()} with its new API key` : `Saved ${draft.name.trim()}`, variant: 'success' })
    }
    setProviderTarget(null)
    reload()
  }

  async function retireProvider(provider: ModelProvider) {
    const retired = await confirm({
      title: `Retire ${provider.name}?`,
      description:
        'It and its configured models leave this organisation, and new agents and runs cannot use them. Agent versions that already use one of its models keep it.',
      confirmLabel: 'Retire model provider',
      variant: 'destructive',
      gate: { kind: 'acknowledge', label: 'Its configured models are retired with it' },
      onConfirm: () => retireModelProvider(provider.id).then(() => null, (error: unknown) => failureMessage(error, 'The model provider was not retired')),
    })
    if (retired) reload()
  }

  async function submitModel(input: CreateConfiguredModelRequest) {
    await createConfiguredModel(input)
    toast({ title: `Created ${input.name}`, variant: 'success' })
    setCreatingModel(false)
    reload()
  }

  async function submitPricing(model: ConfiguredModel, pricing: ModelPricing) {
    await updateConfiguredModelPricing(model.id, pricing)
    toast({ title: `Saved pricing for ${model.name}`, variant: 'success' })
    setPricingTarget(null)
    reload()
  }

  async function retireModel(model: ConfiguredModel) {
    const retired = await confirm({
      title: `Retire ${model.name}?`,
      description: 'New agents and runs cannot use it. Agent versions that already use it keep it, and its name can be used again.',
      confirmLabel: 'Retire configured model',
      variant: 'destructive',
      onConfirm: () => retireConfiguredModel(model.id).then(() => null, (error: unknown) => failureMessage(error, 'The configured model was not retired')),
    })
    if (retired) reload()
  }

  const ownProviders = (providers ?? []).filter((provider) => !isPlatformOwned(provider))
  // A configured model is made on one of the organisation's providers, so neither can be created without seeing them.
  const canCreate = status === 'ready' && providers !== null

  return (
    <Tabs value={tab} onValueChange={(next) => setSearchParams(next === MODELS_TAB ? { tab: MODELS_TAB } : {}, { replace: true })} className="gap-0">
      <PageHeader
        actions={
          !canCreate ? undefined : tab === PROVIDERS_TAB ? (
            <Button onClick={() => setProviderTarget('new')}>New model provider</Button>
          ) : (
            <Button onClick={() => setCreatingModel(true)}>New configured model</Button>
          )
        }
        toolbar={
          <TabsList>
            <TabsTrigger value={PROVIDERS_TAB}>Model providers</TabsTrigger>
            <TabsTrigger value={MODELS_TAB}>Configured models</TabsTrigger>
          </TabsList>
        }
      />
      <TabsContent value={PROVIDERS_TAB}>
        {providers === null ? (
          <EmptyState title="Only organisation admins can see model providers" description="Configured models made on them are listed under Configured models." />
        ) : (
          <ModelProviderList
            status={status}
            providers={providers}
            onEdit={setProviderTarget}
            onRetire={(provider) => void retireProvider(provider)}
            onCreate={() => setProviderTarget('new')}
            onReload={reload}
          />
        )}
      </TabsContent>
      <TabsContent value={MODELS_TAB}>
        <ConfiguredModelList
          status={status}
          models={models}
          providers={providers ?? []}
          onSetPricing={setPricingTarget}
          onRetire={(model) => void retireModel(model)}
          onCreate={canCreate ? () => setCreatingModel(true) : undefined}
          onReload={reload}
        />
      </TabsContent>
      <ModelProviderDialog
        open={providerTarget !== null}
        provider={providerTarget !== null && providerTarget !== 'new' ? providerTarget : undefined}
        onOpenChange={(open) => !open && setProviderTarget(null)}
        onSubmit={submitProvider}
      />
      <ConfiguredModelDialog open={creatingModel} providers={ownProviders} onOpenChange={setCreatingModel} onSubmit={submitModel} />
      <PricingDialog model={pricingTarget} onOpenChange={(open) => !open && setPricingTarget(null)} onSubmit={submitPricing} />
    </Tabs>
  )
}
