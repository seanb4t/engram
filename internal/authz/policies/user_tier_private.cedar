// user-tier-private: a record in the user tier (scope user, rule:user or
// discovery:user) is reachable by its owner alone, for every action. The
// forbid overrides shared-read, so a user-tier record stored `shared` by
// mistake still stays owner-only. Each scope is compared with == rather than
// `in` on a set: a policy that errors at evaluation is skipped, which would
// leave this forbid inert. Under auth-disabled both owners are "", so the
// anonymous bucket keeps its own user-tier records.
forbid (
  principal,
  action,
  resource
)
when {
  resource has scope &&
  (resource.scope == "user" ||
   resource.scope == "rule:user" ||
   resource.scope == "discovery:user") &&
  resource.owner != principal.owner
};
