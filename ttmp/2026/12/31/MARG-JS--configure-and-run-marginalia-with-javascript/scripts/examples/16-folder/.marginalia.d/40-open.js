import { security } from "./lib/queries.js";

export default s => s.page("Open security", p => p
  .at("/security/open")
  .list(security.where(t => t.open > 0).newest().take(3)));
