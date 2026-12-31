import { by } from "marginalia";
import { monthName } from "./lib/months.js";

export default s => s.tickets(t => t
  .folders(by.year)
  .folders(by.month, f => f.order("newest").title(monthName)));
