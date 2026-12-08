exports.onCreateWebpackConfig = ({
  stage,
  rules,
  loaders,
  plugins,
  actions,
}) => {
  actions.setWebpackConfig({
    target: 'node',
  })
}

// /switches/* is a client-side route: one built page renders every switch and layout
// (the Go server serves it for any path under /switches/, see server/api/site.go)
exports.onCreatePage = ({ page, actions }) => {
  if (page.path === '/switches/') {
    actions.createPage({ ...page, matchPath: '/switches/*' })
  }
}
