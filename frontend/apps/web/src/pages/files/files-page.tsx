import { useCallback, useEffect, useRef, useState } from 'react'
import { listAllFiles, uploadFile, type FileOwner, type PlatformFile } from '@/api/files'
import { AlertBanner, PageHeader } from '@/components/branded'
import { FileDetailsDialog } from '@/components/files/file-details-dialog'
import { FileList, type FileListStatus } from '@/components/files/file-list'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { toast } from '@/components/ui/use-toast'

const OWNERS: { value: FileOwner; label: string }[] = [
  { value: 'project', label: 'Project' },
  { value: 'organisation', label: 'Organisation' },
]

/** `/files`: the project's files and the organisation's, one tab each.
 *  Upload goes to the tab open when the file is chosen. */
export function FilesPage() {
  const picker = useRef<HTMLInputElement>(null)
  const [owner, setOwner] = useState<FileOwner>('project')
  const [status, setStatus] = useState<FileListStatus>('loading')
  const [files, setFiles] = useState<PlatformFile[]>([])
  const [uploading, setUploading] = useState(false)
  const [refusal, setRefusal] = useState<string | null>(null)
  const [opened, setOpened] = useState<PlatformFile | null>(null)
  // The tab open now: an upload that finishes after a tab switch reloads only its own tab.
  const openTab = useRef(owner)
  // Only the newest read may fill the list: switching tabs leaves the old tab's read in flight.
  const latestRead = useRef(0)

  const reload = useCallback(() => {
    const read = ++latestRead.current
    setStatus('loading')
    listAllFiles(owner).then(
      (list) => {
        if (read !== latestRead.current) return
        // Newest first: the API lists oldest first, and the file just uploaded is the one looked for.
        setFiles([...list].reverse())
        setStatus('ready')
      },
      () => {
        if (read === latestRead.current) setStatus('error')
      },
    )
  }, [owner])

  // `ProjectGate` remounts this page when the project changes, so it loads afresh.
  useEffect(reload, [reload])

  async function upload(target: FileOwner, file: File) {
    setRefusal(null)
    setUploading(true)
    try {
      await uploadFile(target, file)
      toast({ title: `Uploaded ${file.name} to the ${target}'s files`, variant: 'success' })
      if (openTab.current === target) reload()
    } catch (error) {
      setRefusal((error as Error).message)
    } finally {
      setUploading(false)
    }
  }

  const choose = () => picker.current!.click()

  return (
    <Tabs
      value={owner}
      onValueChange={(value) => {
        setRefusal(null)
        openTab.current = value as FileOwner
        setOwner(value as FileOwner)
      }}
    >
      <PageHeader
        toolbar={
          <TabsList>
            {OWNERS.map((tab) => (
              <TabsTrigger key={tab.value} value={tab.value}>
                {tab.label}
              </TabsTrigger>
            ))}
          </TabsList>
        }
        actions={
          <Button loading={uploading} loadingText="Uploading" onClick={choose}>
            Upload file
          </Button>
        }
      />
      <input
        ref={picker}
        type="file"
        hidden
        aria-label="File to upload"
        onChange={(event) => {
          const [file] = event.target.files!
          // Clearing lets the same file be chosen again after a failure.
          event.target.value = ''
          if (file) void upload(owner, file)
        }}
      />
      {refusal && (
        <div className="px-4 pb-2">
          <AlertBanner>{refusal}</AlertBanner>
        </div>
      )}
      <FileList owner={owner} status={status} files={files} onOpen={setOpened} onUpload={choose} onReload={reload} />
      <FileDetailsDialog owner={owner} file={opened} onOpenChange={(open) => !open && setOpened(null)} />
    </Tabs>
  )
}
