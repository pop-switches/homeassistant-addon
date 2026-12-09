import * as React from "react"
import { Link as GatsbyLink } from "gatsby"
import { Flex, IconButton, Text } from "@radix-ui/themes"
import { ChevronRightIcon, ExclamationTriangleIcon, TrashIcon } from "@radix-ui/react-icons"

export type NavRowProps = {
  title: string
  subtitle?: string
  // Shown after the subtitle; `warning` adds a warning icon
  detail?: { text: string; warning?: boolean }
  to: string
  onDelete: () => void
}

// A list row that navigates to `to` when clicked, with a separate delete button
const NavRow: React.FC<NavRowProps> = ({ title, subtitle, detail, to, onDelete }) => (
  <Flex
    align="center"
    style={{
      border: "1px solid var(--gray-a6)",
      borderRadius: "var(--radius-3)",
      background: "var(--color-panel-solid)",
      overflow: "hidden",
    }}
  >
    <GatsbyLink
      to={to}
      style={{ flexGrow: 1, display: "flex", alignItems: "center", padding: 16, color: "inherit", textDecoration: "none" }}
    >
      <Flex direction="column" flexGrow="1">
        <Text size="3" weight="medium">{title}</Text>
        {subtitle && <Text size="2" color="gray">{subtitle}</Text>}
        {detail && (
          <Flex align="center" gap="1">
            {detail.warning && <ExclamationTriangleIcon color="var(--amber-11)" aria-label="Warning" />}
            <Text size="2" color={detail.warning ? "amber" : "gray"}>{detail.text}</Text>
          </Flex>
        )}
      </Flex>
      <ChevronRightIcon color="var(--gray-11)" aria-hidden />
    </GatsbyLink>
    <IconButton
      variant="ghost"
      color="red"
      aria-label={`Delete ${title}`}
      onClick={onDelete}
      style={{ margin: "0 12px" }}
    >
      <TrashIcon />
    </IconButton>
  </Flex>
)

export default NavRow
