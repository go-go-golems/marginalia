import { security } from "./lib/queries.js";

export default s => s.page("Security", p => p
  .at("/security")
  .list(security.newest().take(3)));
