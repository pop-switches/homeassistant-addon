import * as React from "react"
import { Config, DefaultApi, ListExecutablesResponseBody } from "../api"
import { createApi } from "../apiClient"
import { fetchLayoutDefinitions } from "../api/convenience"

export type ConfigContextValue = {
  api: DefaultApi
  // Undefined until the first load finishes
  config?: Config
  executables: ListExecutablesResponseBody["executables"]
  loading: boolean
  error?: string
  // Persists the config and updates the shared copy. Throws if the save fails.
  saveConfig: (config: Config) => Promise<Config>
}

const ConfigContext = React.createContext<ConfigContextValue | undefined>(undefined)

// Loads the layout definitions, config and executables once, and shares them with every page
export const ConfigProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  // Created in an effect-safe way: the base URL depends on window, which only exists in the browser
  const api = React.useMemo(() => createApi(), [])

  const [config, setConfig] = React.useState<Config | undefined>(undefined)
  const [executables, setExecutables] = React.useState<ConfigContextValue["executables"]>({})
  const [loading, setLoading] = React.useState(true)
  const [error, setError] = React.useState<string | undefined>(undefined)

  React.useEffect(() => {
    let cancelled = false

    // Layout definitions populate globals the editors read, so they load before the config
    fetchLayoutDefinitions()
      .then(() => api.getConfig())
      .then(response => {
        if (cancelled) return
        setConfig({ ...response, switchesV2: response.switchesV2 ?? {} })
      })
      .catch(err => {
        console.error(err)
        if (!cancelled) setError(String(err))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    api
      .listExecutables()
      .then(response => {
        if (!cancelled) setExecutables(response.executables ?? {})
      })
      .catch(err => console.error(err))

    return () => {
      cancelled = true
    }
  }, [api])

  const saveConfig = React.useCallback(async (next: Config) => {
    const saved = await api.putConfig(next)
    // New object so consumers re-render even when callers mutated the config in place
    setConfig({ ...saved, switchesV2: saved.switchesV2 ?? {} })
    return saved
  }, [api])

  const value = React.useMemo(
    () => ({ api, config, executables, loading, error, saveConfig }),
    [api, config, executables, loading, error, saveConfig],
  )

  return <ConfigContext.Provider value={value}>{children}</ConfigContext.Provider>
}

export function useConfig(): ConfigContextValue {
  const value = React.useContext(ConfigContext)
  if (!value) {
    throw new Error("useConfig must be used inside a ConfigProvider")
  }
  return value
}
