import * as React from "react"

import type { Area } from "../api"
import { createApi } from "../apiClient"

// Loads the Home Assistant areas once. `areas` stays undefined while loading or if the request
// failed, so callers can avoid flagging an area as missing when the list simply isn't known.
export function useAreas(onError?: (err: unknown) => void): { areas?: Area[]; nameOf: (areaId: string) => string | undefined } {
  const [areas, setAreas] = React.useState<Area[] | undefined>(undefined)

  React.useEffect(() => {
    createApi()
      .listAreas()
      .then(response => setAreas(response.areas ?? []))
      .catch(err => {
        console.error(err)
        onError?.(err)
      })
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const nameOf = React.useCallback(
    (areaId: string) => areas?.find(a => a.areaId === areaId)?.name,
    [areas],
  )

  return { areas, nameOf }
}
