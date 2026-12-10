// Where the house's pages live. They're in the admin dashboard in cut 1; the client apps (cut 2)
// reuse these components under their own paths.
export const houseBase = '/admin/house'

/** The page of a place (or the house when there's no id). */
export const placeHref = (id?: number | null) => (id ? `${houseBase}/${id}` : houseBase)
