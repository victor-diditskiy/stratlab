import type { SavedFilter } from '../../types'

export interface TsAutocompleteProps {
  availableTradingSystems: string[]
  tsSearch: string
  showTsDropdown: boolean
  filterValue: { tsName?: string; parameters: Record<string, (string | number | boolean)[]>; executionIDs: string[] }
  onSelect: (tsName: string) => void
  onRemove: () => void
  onSearchChange: (v: string) => void
  onShowDropdown: (v: boolean) => void
}

export interface ExecutionIdInputProps {
  executionIDSearch: string
  onSearchChange: (v: string) => void
  onShowDropdown: (v: boolean) => void
}

export interface DateMultiselectProps {
  direction: 'from' | 'to'
  searchValue: string
  showDropdown: boolean
  selectedDates: Set<string>
  filteredDates: string[]
  onSearchChange: (v: string) => void
  onShowDropdown: (v: boolean) => void
  onSelectDate: (val: string) => void
  onApply: () => void
}

export interface LabelAutocompleteProps {
  availableLabels: string[]
  labelSearch: string
  selectedLabel: string
  showLabelDropdown: boolean
  showLabelValueDropdown: boolean
  labelValue: string
  filteredLabelValues: string[]
  selectedValues: Set<string>
  onLabelSearchChange: (v: string) => void
  onShowLabelDropdown: (v: boolean) => void
  onShowLabelValueDropdown: (v: boolean) => void
  onSelectLabel: (label: string) => void
  onLabelValueChange: (v: string) => void
  onToggleLabelValue: (val: string) => void
  onAddFilter: () => void
  isAddButtonDisabled: boolean
  onSaveFilter?: ((name: string) => void) | undefined
  onShowSaveModal: (v: boolean) => void
}

export interface FilterChipsProps {
  groupedParameters: { label: string; values: string; original: string[] }[]
  executionIDs: string[]
  onRemoveParameter: (name: string) => void
  onRemoveExecutionID: (id: string) => void
  onEditParameter?: (label: string) => void
}

export interface StandardFiltersModalProps {
  show: boolean
  onClose: () => void
  standardFilters: { name: string; trading_system: string; parameters: { name: string; type: string; values?: string[] }[] }[]
  loading: boolean
  expandedFilters: Set<string>
  onToggleFilterExpand: (id: string) => void
  onApplyStandardFilter: (filter: { name: string; trading_system: string; parameters: { name: string; type: string; values?: string[] }[] }) => void
}

export interface SavedFiltersModalProps {
  show: boolean
  onClose: () => void
  savedFilters: SavedFilter[]
  expandedFilters: Set<string>
  editingFilterId: string | null
  editingFilterName: string
  storageKey: string
  onToggleFilterExpand: (id: string) => void
  onApplyFilter: (filter: SavedFilter) => void
  onDeleteFilter: (id: string) => void
  onStartEdit: (filter: SavedFilter) => void
  onSaveEdit: () => void
  onCancelEdit: () => void
  onEditingFilterNameChange: (v: string) => void
}

export interface SaveFilterModalProps {
  show: boolean
  onClose: () => void
  saveName: string
  onNameChange: (v: string) => void
  onSave: () => void
}
