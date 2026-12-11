// Friendly names for the API's types, generated from internal/api/openapi.yaml (make api-types).
import type { components } from './schema'

type S = components['schemas']

export type Person = S['Person']
export type HearthEvent = S['Event']
export type LiveMessage = S['LiveMessage']
export type Status = S['Status']

export type Place = S['Place']
export type PlaceKind = S['PlaceKind']
export type View = S['View']
export type CellType = S['CellType']
export type Cell = S['Cell']
export type Size = S['Size']
export type NewPlace = S['NewPlace']
export type PlaceChange = S['PlaceChange']
export type LayoutChange = S['LayoutChange']
export type LayoutResult = S['LayoutResult']
export type Template = S['Template']
export type TemplateCell = S['TemplateCell']
export type Geometry = S['Geometry']
export type PlanShape = S['PlanShape']
export type PlanPlace = S['PlanPlace']
export type PlanChange = S['PlanChange']
export type PlanResult = S['PlanResult']
export type Item = S['Item']
export type ItemChange = S['ItemChange']
