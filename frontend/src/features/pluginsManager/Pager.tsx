import { ChevronLeft, ChevronRight } from 'lucide-react'
import { Button } from '../../components/ui/button'
import { useT } from '../../contexts/TranslationContext'
import { PAGE_SIZES } from './usePagedFilter'

interface PagerProps {
  total: number
  page: number
  pageCount: number
  pageSize: number
  onPage: (page: number) => void
  onPageSize: (size: number) => void
}

/** Footer shared by the manager tabs: result count, page size and page navigation. */
export function Pager({ total, page, pageCount, pageSize, onPage, onPageSize }: PagerProps) {
  const { t } = useT()
  return (
    <div className="flex items-center justify-between gap-3 border-t border-border px-4 py-2 text-xs text-muted-foreground">
      <span>
        {total} {t('plugins_manager.items', 'item(s)')}
      </span>
      <div className="flex items-center gap-2">
        <label className="flex items-center gap-1">
          <span>{t('plugins_manager.per_page', 'Per page')}</span>
          <select
            value={pageSize}
            onChange={(event) => onPageSize(Number(event.target.value))}
            className="h-7 rounded-md border border-border bg-background px-1 text-xs text-foreground"
            aria-label={t('plugins_manager.per_page', 'Per page')}
          >
            {PAGE_SIZES.map((size) => (
              <option key={size} value={size}>
                {size}
              </option>
            ))}
          </select>
        </label>
        <Button
          size="sm"
          variant="ghost"
          disabled={page <= 1}
          onClick={() => onPage(page - 1)}
        >
          <ChevronLeft aria-hidden />
          {t('plugins_manager.prev', 'Prev')}
        </Button>
        <span className="tabular-nums">
          {page} / {pageCount}
        </span>
        <Button
          size="sm"
          variant="ghost"
          disabled={page >= pageCount}
          onClick={() => onPage(page + 1)}
        >
          {t('plugins_manager.next', 'Next')}
          <ChevronRight aria-hidden />
        </Button>
      </div>
    </div>
  )
}
