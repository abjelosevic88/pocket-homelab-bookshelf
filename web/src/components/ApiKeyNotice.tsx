import { Icon } from './icons'

/** Automatic AI writing runs on the person's Anthropic API key in Pocket AI
 *  (a Claude subscription is for their own use): say so, with the way there. */
export function ApiKeyNotice({ url, text, className = '' }: { url?: string; text?: string; className?: string }) {
  return (
    <div className={`callout info small ${className}`}>
      <Icon name="info" size={15} />
      <span>
        {text || 'Writing characters, summaries and facts for new books happens automatically, so it needs an API key (Anthropic, OpenAI or Google) in Pocket AI.'}
        {url && <> <a href={url} target="_blank" rel="noreferrer">Set it up →</a></>}
      </span>
    </div>
  )
}
