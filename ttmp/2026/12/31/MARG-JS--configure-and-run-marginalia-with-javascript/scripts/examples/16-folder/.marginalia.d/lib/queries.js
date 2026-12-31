import { tickets } from "marginalia";

export const security = tickets().where(t => t.topics.includes("security"));
