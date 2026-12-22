import { createFileRoute } from '@tanstack/react-router'

import { TradeFinder } from '../features/trade-finder/TradeFinder'

export const Route = createFileRoute('/')({
  component: TradeFinder,
})
