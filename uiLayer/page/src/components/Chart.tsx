import { BarChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import { init, use as register, type EChartsType } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import type { EChartsOption } from 'echarts'
import { useEffect, useRef } from 'react'

register([BarChart, GridComponent, TooltipComponent, CanvasRenderer])

interface Props {
  option: EChartsOption
  label: string
  className?: string
  onPick?: (event: { dataIndex: number; seriesIndex?: number }) => void
}

export function Chart({ option, label, className = 'h-64', onPick }: Props) {
  const box = useRef<HTMLDivElement>(null)
  const chart = useRef<EChartsType>(undefined)
  const pick = useRef(onPick)
  useEffect(() => {
    pick.current = onPick
  }, [onPick])

  useEffect(() => {
    if (!box.current) return
    const created = init(box.current, null, { renderer: 'canvas' })
    chart.current = created
    created.on('click', (event) => pick.current?.({ dataIndex: event.dataIndex, seriesIndex: event.seriesIndex }))
    const observer = new ResizeObserver(() => created.resize())
    observer.observe(box.current)
    return () => {
      observer.disconnect()
      created.dispose()
      chart.current = undefined
    }
  }, [])

  useEffect(() => {
    chart.current?.setOption({ animationDuration: 350, animationDurationUpdate: 250, ...option }, { notMerge: true })
  }, [option])

  return <div ref={box} role="img" aria-label={label} className={`w-full ${className}`} />
}
