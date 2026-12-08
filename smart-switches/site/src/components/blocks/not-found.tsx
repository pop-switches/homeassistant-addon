import * as React from "react"
import { Link as GatsbyLink } from "gatsby"
import { Flex, Text } from "@radix-ui/themes"

const NotFound: React.FC<{ what: string, backTo: string, backLabel: string }> = ({ what, backTo, backLabel }) => (
  <Flex direction="column" gap="2">
    <Text size="3">{what} doesn't exist.</Text>
    <Text size="2" asChild color="blue"><GatsbyLink to={backTo}>{backLabel}</GatsbyLink></Text>
  </Flex>
)

export default NotFound
