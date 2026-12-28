import type { ButtonHTMLAttributes, HTMLAttributes, InputHTMLAttributes } from 'react'
import { cn } from '@/lib/utils'

/**
 * Lightweight React + Tailwind primitives following @hanzo/gui + @hanzo/design
 * tokens (pure neutral monochrome palette, crisp control heights, 1px hairline
 * borders, zero blue tint).
 */

interface CardProps extends HTMLAttributes<HTMLDivElement> {
  bordered?: boolean
  padded?: boolean
}

export function Card({ bordered, padded = true, className, children, ...rest }: CardProps) {
  return (
    <div
      className={cn(
        'rounded-xl bg-card text-card-foreground',
        bordered && 'border border-border',
        padded && 'p-4',
        className,
      )}
      {...rest}
    >
      {children}
    </div>
  )
}

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  /** React-Native-Web-style press handler (mapped to onClick). */
  onPress?: () => void
  chromeless?: boolean
  circular?: boolean
  variant?: 'default' | 'primary' | 'ghost'
  /** @hanzo/gui size token ("$2" | "$3" | "$4") */
  size?: string
}

export function Button({
  onPress,
  chromeless,
  circular,
  variant = 'default',
  size = '$3',
  className,
  children,
  onClick,
  ...rest
}: ButtonProps) {
  const isGhost = chromeless || variant === 'ghost'
  const sizeClass =
    size === '$2'
      ? circular
        ? 'h-7 w-7'
        : 'h-7 px-2.5 text-xs'
      : circular
        ? 'h-9 w-9'
        : 'h-9 px-3 text-[13px]'

  return (
    <button
      type="button"
      {...rest}
      onClick={onPress ?? onClick}
      className={cn(
        'inline-flex cursor-pointer items-center justify-center gap-1.5 font-medium transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-45',
        sizeClass,
        circular ? 'rounded-full' : 'rounded-lg',
        variant === 'primary' &&
          'bg-primary text-primary-foreground hover:bg-primary/90',
        !isGhost &&
          variant === 'default' &&
          'border border-border bg-secondary/60 text-foreground hover:bg-accent',
        isGhost && 'text-muted-foreground hover:bg-accent/70 hover:text-foreground',
        className,
      )}
    >
      {children}
    </button>
  )
}

export function Separator({ vertical, className }: { vertical?: boolean; className?: string }) {
  return <div className={cn('bg-border', vertical ? 'w-px' : 'h-px w-full', className)} />
}

export function Spinner({ size = 'small', className }: { size?: 'small' | 'large'; color?: string; className?: string }) {
  return (
    <div
      role="status"
      aria-label="Loading"
      className={cn(
        'animate-spin rounded-full border-2 border-current border-t-transparent text-muted-foreground',
        size === 'large' ? 'h-8 w-8' : 'h-4 w-4',
        className,
      )}
    />
  )
}

interface InputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'onChange' | 'size'> {
  /** React-Native-Web-style text handler (mapped to onChange). */
  onChangeText?: (text: string) => void
  size?: string
}

export function Input({ onChangeText, size: _size, className, ...rest }: InputProps) {
  return (
    <input
      className={cn(
        'h-9 rounded-lg border border-border bg-muted/40 px-3 text-sm text-foreground placeholder:text-muted-foreground/60 transition-colors focus:border-foreground/25 focus:bg-card focus:outline-none focus:ring-1 focus:ring-ring',
        className,
      )}
      onChange={(e) => onChangeText?.(e.target.value)}
      {...rest}
    />
  )
}

interface ImageProps {
  source: { uri: string }
  alt?: string
  width?: number
  height?: number
  className?: string
}

export function Image({ source, alt = '', width, height, className }: ImageProps) {
  return <img src={source.uri} alt={alt} width={width} height={height} className={className} />
}
