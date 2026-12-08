import * as React from "react"
import { Link as GatsbyLink } from "gatsby"
import { Flex, Link, Text } from "@radix-ui/themes"

const NotFound: React.FC<{ what: string, backTo: string, backLabel: string }> = ({ what, backTo, backLabel }) => (
  <Flex direction="column" gap="2">
    <Text size="3">{what} doesn't exist.</Text>
    <Link size="2" asChild><GatsbyLink to={backTo}>{backLabel}</GatsbyLink></Link>
  </Flex>
)

export default NotFound
