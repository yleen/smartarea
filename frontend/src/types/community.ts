// 社区相关类型定义

export interface Community {
  id: number
  name: string
  description?: string
  address: string
  contact_phone?: string
  contact_email?: string
  manager_id?: number
  status: 'active' | 'inactive' | 'maintenance'
  created_at: string
  updated_at: string
  manager?: UserSimple
  building_count?: number
  unit_count?: number
  resident_count?: number
}

export interface Building {
  id: number
  community_id: number
  name: string
  address?: string
  floors: number
  units_per_floor: number
  elevator_count?: number
  parking_spots?: number
  status: 'active' | 'inactive' | 'maintenance'
  created_at: string
  updated_at: string
  community: Community
  unit_count?: number
}

export interface Unit {
  id: number
  building_id: number
  community_id: number
  unit_number: string
  floor: number
  area: number
  bedrooms: number
  bathrooms: number
  unit_type: 'residential' | 'commercial' | 'office' | 'storage'
  status: 'vacant' | 'occupied' | 'maintenance' | 'reserved'
  rent_amount?: number
  owner_id?: number
  tenant_id?: number
  lease_start?: string
  lease_end?: string
  created_at: string
  updated_at: string
  building: Building
  community: Community
  owner?: UserSimple
  tenant?: UserSimple
}

export interface UserSimple {
  id: number
  username: string
  real_name?: string
  avatar?: string
  role: string
}

export interface CreateCommunityForm {
  name: string
  description?: string
  address: string
  contact_phone?: string
  contact_email?: string
  manager_id?: number
}

export interface CreateBuildingForm {
  community_id: number
  name: string
  address?: string
  floors: number
  units_per_floor: number
  elevator_count?: number
  parking_spots?: number
}

export interface CreateUnitForm {
  building_id: number
  community_id: number
  unit_number: string
  floor: number
  area: number
  bedrooms: number
  bathrooms: number
  unit_type: string
  rent_amount?: number
  owner_id?: number
  tenant_id?: number
}

export interface CommunityQueryParams {
  page?: number
  page_size?: number
  keyword?: string
  status?: string
  manager_id?: number
}

export interface BuildingQueryParams {
  page?: number
  page_size?: number
  community_id?: number
  keyword?: string
  status?: string
}

export interface UnitQueryParams {
  page?: number
  page_size?: number
  community_id?: number
  building_id?: number
  keyword?: string
  status?: string
  unit_type?: string
  owner_id?: number
  tenant_id?: number
}

export interface CommunityListResponse {
  data: Community[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface BuildingListResponse {
  data: Building[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface UnitListResponse {
  data: Unit[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

export interface CommunityStats {
  total_communities: number
  active_communities: number
  total_buildings: number
  total_units: number
  occupied_units: number
  vacant_units: number
  occupancy_rate: number
}
