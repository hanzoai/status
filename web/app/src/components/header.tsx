import { useState, useEffect } from 'react'
import { Button, Image, Separator } from '@/components/ui'
import { Menu, X, ArrowUpRight } from 'lucide-react'
import { getLogo, getLink, getConfig } from '@/lib/config'
import type { UIButton } from '@/lib/types'

export function Header() {
  const [logo, setLogo] = useState('')
  const [link, setLink] = useState<string | null>(null)
  const [buttons, setButtons] = useState<UIButton[]>([])
  const [title, setTitle] = useState('Status')
  const [mobileOpen, setMobileOpen] = useState(false)

  useEffect(() => {
    const cfg = getConfig()
    setLogo(getLogo())
    setLink(getLink())
    setButtons(cfg.buttons ?? [])
    setTitle(cfg.title || 'Status')
  }, [])

  const Wrapper = link ? 'a' : 'div'
  const wrapperProps = link
    ? { href: link, target: '_blank' as const, rel: 'noopener noreferrer' }
    : {}

  const orgName = title.replace(/\s*Status\s*$/i, '').trim()
  const ctaLabel = orgName && orgName !== 'Status' ? `Try ${orgName}` : null

  return (
    <header className="sticky top-0 z-40 border-b border-border bg-background/85 pt-[env(safe-area-inset-top)] backdrop-blur-xl supports-[backdrop-filter]:bg-background/70">
      <div className="container mx-auto max-w-7xl px-4 sm:px-6">
        <div className="flex h-14 items-center justify-between gap-4">
          <Wrapper
            {...wrapperProps}
            className={`flex items-center gap-2.5 ${link ? 'transition-opacity hover:opacity-80' : ''}`}
          >
            <div className="flex shrink-0 items-center">
              {logo ? (
                <Image
                  source={{ uri: logo }}
                  alt=""
                  height={24}
                  className="h-6 w-auto max-w-[120px] shrink-0 object-contain object-left dark:invert"
                />
              ) : (
                <DefaultMark />
              )}
            </div>
            <Separator vertical className="h-4" />
            <span className="text-[13px] font-medium tracking-tight text-muted-foreground">Status</span>
          </Wrapper>

          <div className="flex items-center gap-1.5">
            {buttons.length > 0 && (
              <nav className="hidden items-center gap-0.5 md:flex">
                {buttons.map((btn) => (
                  <a
                    key={btn.name}
                    href={btn.link}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex h-8 items-center rounded-full px-3 text-[13px] font-medium text-muted-foreground transition-colors hover:bg-accent/70 hover:text-foreground"
                  >
                    {btn.name}
                  </a>
                ))}
              </nav>
            )}

            {ctaLabel && link && (
              <a
                href={link}
                target="_blank"
                rel="noopener noreferrer"
                className="ml-1.5 hidden h-8 items-center gap-1 rounded-full border border-border bg-transparent px-3.5 text-[13px] font-medium text-foreground transition-colors hover:border-foreground/30 hover:bg-accent/70 md:inline-flex"
              >
                {ctaLabel}
                <ArrowUpRight className="h-3.5 w-3.5 text-muted-foreground" />
              </a>
            )}

            {(buttons.length > 0 || ctaLabel) && (
              <Button
                chromeless
                circular
                size="$3"
                className="md:hidden"
                onPress={() => setMobileOpen(!mobileOpen)}
                aria-label={mobileOpen ? 'Close menu' : 'Open menu'}
              >
                {mobileOpen ? <X className="h-4 w-4" /> : <Menu className="h-4 w-4" />}
              </Button>
            )}
          </div>
        </div>

        {mobileOpen && (
          <nav className="border-t border-border pb-4 pt-3 md:hidden">
            <div className="space-y-1">
              {buttons.map((btn) => (
                <a
                  key={btn.name}
                  href={btn.link}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="flex h-10 items-center rounded-lg px-3 text-sm font-medium text-muted-foreground transition-colors hover:bg-accent hover:text-foreground"
                  onClick={() => setMobileOpen(false)}
                >
                  {btn.name}
                </a>
              ))}
              {ctaLabel && link && (
                <a
                  href={link}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="mt-2 flex h-10 items-center justify-center gap-1.5 rounded-full border border-border bg-transparent px-4 text-sm font-medium text-foreground transition-colors hover:border-foreground/30 hover:bg-accent/70"
                  onClick={() => setMobileOpen(false)}
                >
                  {ctaLabel}
                  <ArrowUpRight className="h-3.5 w-3.5 text-muted-foreground" />
                </a>
              )}
            </div>
          </nav>
        )}
      </div>
    </header>
  )
}

function DefaultMark() {
  return (
    <svg viewBox="0 0 67 67" className="h-6 w-6 dark:invert" xmlns="http://www.w3.org/2000/svg">
      <path d="M22.21 67V44.6369H0V67H22.21Z" fill="#000" />
      <path d="M0 44.6369L22.21 46.8285V44.6369H0Z" fill="#999" />
      <path d="M66.7038 22.3184H22.2534L0.0878906 44.6367H44.4634L66.7038 22.3184Z" fill="#000" />
      <path d="M22.21 0H0V22.3184H22.21V0Z" fill="#000" />
      <path d="M66.7198 0H44.5098V22.3184H66.7198V0Z" fill="#000" />
      <path d="M66.6753 22.3185L44.5098 20.0822V22.3185H66.6753Z" fill="#999" />
      <path d="M66.7198 67V44.6369H44.5098V67H66.7198Z" fill="#000" />
    </svg>
  )
}
