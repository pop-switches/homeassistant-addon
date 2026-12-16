import * as React from "react"
import { Link as GatsbyLink } from "gatsby"
import Link from "@mui/material/Link"
import Stack from "@mui/material/Stack"
import Typography from "@mui/material/Typography"

const NotFound: React.FC<{ what: string, backTo: string, backLabel: string }> = ({ what, backTo, backLabel }) => (
  <Stack spacing={1}>
    <Typography>{what} doesn't exist.</Typography>
    <Link component={GatsbyLink} to={backTo} variant="body2">{backLabel}</Link>
  </Stack>
)

export default NotFound
