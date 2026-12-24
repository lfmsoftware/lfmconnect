**English** | [Suomi](SECURITY.fi.md)

# Reporting a security problem

LFMconnect controls real transmitters, so please tell us about a weakness before
anyone can misuse it.

**Do not open an issue or a pull request about it.** Others can read those, and a
fix in a pull request shows the weakness too.

## How to report

- **While this repository is private:** send a private message to the maintainer,
  Kauto Huopio (`khuopio`), the same way you were invited to the project. GitHub
  has no private reports for private repositories.
- **When it is public:** open the repository's **Security** tab and choose **Report
  a vulnerability**. Only you and the maintainer see the report.

Tell us, as far as you know:

- which part it is in: control node, radio node, web dispatcher, Android app or
  installer
- the version, shown by `-version`, under **About** or next to the control node's
  name
- what somebody could do with it, and what they need for it, such as an account
- the steps to repeat it

Leave out passwords, keys, and the names and addresses of real installations. Try
things only on your own test system, never on a network that others use.

**If a transmitter is stuck on or somebody is misusing a network right now,** do not
wait for an answer. Switch off the radio, and tell the people who run that network.

## What happens then

The maintainer confirms the problem, prepares the fix privately and makes a new
release. After that the problem is described openly, with thanks to you if you
like. This is a volunteer project, so there is no promised time.

## Which versions get fixes

Only the newest release. Update to it before you report, if you can.
