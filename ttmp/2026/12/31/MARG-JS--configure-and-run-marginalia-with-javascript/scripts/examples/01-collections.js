const { site } = require("marginalia");

module.exports = site("Glimmung OS")
  .lead("Each lab adds one ability to an operating system.")
  .collection("Labs", c => c
    .files("handbook/[0-9][0-9]-*.md")
    .one("Lab")
    .milestone("lab-")
    .home())
  .collection("Reports", {
    files: ["reports/overview.md", "reports/*.md"],
    about: "What was measured.",
  });
