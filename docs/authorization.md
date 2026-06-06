# Authorization Matrix

PollaVAR uses two levels of authorization:

- Global user role: stored in `users.role`.
- Pool role: stored in `pool_participants.role` for each pool.

The backend is the source of truth for authorization. Frontend visibility only improves the user experience and must not be treated as security.

## Roles

| Role | Scope | Meaning |
| --- | --- | --- |
| `participant` | Global and pool | Regular user that can join pools and submit predictions. |
| `pool_admin` | Pool | User that can configure and operate a specific pool. |
| `collection_responsible` | Pool responsibility | User configured as responsible for payment collection in a pool. |
| `superadmin` | Global | Platform operator. Reserved for platform-wide administration. |

`users.role = pool_admin` exists for backward compatibility, but pool administration must be decided with `pool_participants.role` for the target pool.

## Permissions

| Capability | Participant | Pool admin | Collection responsible | Superadmin |
| --- | --- | --- | --- | --- |
| View joined pool | Yes | Yes | Yes, if member | Platform-level only when explicitly implemented |
| Submit own predictions before close | Yes | Yes | Yes, if member | No implicit pool access |
| View ranking, rules and prizes | Yes | Yes | Yes, if member | No implicit pool access |
| Configure scoring rules | No | Yes | No | No implicit pool access |
| Configure prediction settings | No | Yes | No | No implicit pool access |
| Configure pool theme | No | Yes | No | No implicit pool access |
| Configure prize rules | No | Yes | No | No implicit pool access |
| Manage payments | No | Yes | Yes | No implicit pool access |
| Load official match/global results | No | Yes | No | No implicit pool access |
| Generate closed prediction snapshots | No | Yes | No | No implicit pool access |
| Configure tournament brackets/tiebreakers | No | Requires admin endpoint policy | No | Yes where endpoint is global |

## Error Semantics

| Scenario | Error |
| --- | --- |
| Missing or invalid session | `401 unauthorized` |
| Authenticated user lacks permission | `403 forbidden` |
| User is not a member of a pool | Repository should avoid leaking pool details and return a not-found or forbidden-safe error according to the endpoint contract. |
| User must change password first | `403 password_change_required` |

