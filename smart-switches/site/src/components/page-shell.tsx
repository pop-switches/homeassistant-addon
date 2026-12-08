import * as React from "react"
import { Link as GatsbyLink } from "gatsby"
import { Box, Flex, Heading, Link, Text } from "@radix-ui/themes"
import { ChevronRightIcon } from "@radix-ui/react-icons"

export type Crumb = {
  label: string
  // Omit for the current page
  to?: string
}

// Builders for page URLs. Everything under /switches/ is one client-side route
// (src/pages/switches.tsx), so there is no built page per switch; the Go server falls back
// to that page for these paths (see server/api/site.go).
export const homePath = () => "/"
export const switchPath = (name: string) => `/switches/${encodeURIComponent(name)}`
export const layoutPath = (name: string, layout: string) =>
  `${switchPath(name)}/layouts/${encodeURIComponent(layout)}`

// Match the title of Home Assistant's top app bar (--ha-font-size-xl / --ha-font-weight-normal,
// copied from HA by static/ha-theme.js). Fallbacks are HA's own values (20px / 400).
const navTitleStyle: React.CSSProperties = {
  fontSize: "var(--ha-font-size-xl, 20px)",
  fontWeight: "var(--ha-font-weight-normal, 400)",
  lineHeight: "var(--ha-line-height-condensed, 1.2)",
}

const Breadcrumbs: React.FC<{ crumbs: Crumb[] }> = ({ crumbs }) => (
  <nav aria-label="Breadcrumb">
    <Flex align="center" gap="2" wrap="wrap" asChild>
      <ol style={{ listStyle: "none", margin: 0, padding: 0 }}>
        {crumbs.map((crumb, i) => {
          const last = i === crumbs.length - 1
          return (
            <Flex asChild align="center" gap="2" key={`${i}-${crumb.label}`}>
              <li>
                {crumb.to && !last ? (
                  <Link underline="hover" asChild>
                    <GatsbyLink to={crumb.to} style={navTitleStyle}>{crumb.label}</GatsbyLink>
                  </Link>
                ) : (
                  <Text style={navTitleStyle} aria-current={last ? "page" : undefined}>{crumb.label}</Text>
                )}
                {!last && <ChevronRightIcon width="20" height="20" color="var(--gray-11)" aria-hidden />}
              </li>
            </Flex>
          )
        })}
      </ol>
    </Flex>
  </nav>
)

export type PageShellProps = {
  crumbs: Crumb[]
  title?: string
  // Rendered on the right of the title row
  actions?: React.ReactNode
  children: React.ReactNode
}

const PageShell: React.FC<PageShellProps> = ({ crumbs, title, actions, children }) => (
  <main style={{ minHeight: "100vh", color: "var(--gray-12)", background: "var(--color-background)" }}>
    <Box
      px="4"
      py="3"
      style={{
        position: "sticky",
        top: 0,
        zIndex: 10,
        background: "var(--color-panel-solid)",
        borderBottom: "1px solid var(--gray-a6)",
      }}
    >
      <Breadcrumbs crumbs={crumbs} />
    </Box>
    <Box px="4" pt="5" pb="9" style={{ maxWidth: 900, margin: "0 auto" }}>
      {(title || actions) && (
        <Flex align="center" justify="between" mb="4" gap="3">
          <Heading as="h1" size="6">{title}</Heading>
          {actions}
        </Flex>
      )}
      {children}
    </Box>
  </main>
)

export default PageShell
