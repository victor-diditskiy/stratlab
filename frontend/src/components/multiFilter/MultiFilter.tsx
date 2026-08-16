import { useState, useMemo, useCallback } from 'react'
import { useScenarioFilters } from '../../api/hooks'
import {
  useLabelAutocomplete,
  useDateMultiselect,
  useSavedFilters,
  useTsAutocomplete,
  useExecutionId,
  useEnterHandler,
} from '../../hooks'
import type { LabelFilterState, MultiFilterProps, SavedFilter } from '../../types'
import { TsAutocomplete } from './TsAutocomplete'
import { ExecutionIdInput } from './ExecutionIdInput'
import { DateMultiselect } from './DateMultiselect'
import { LabelAutocomplete } from './LabelAutocomplete'
import { FilterChips } from './FilterChips'
import { StandardFiltersModal } from './StandardFiltersModal'
import { SavedFiltersModal } from './SavedFiltersModal'
import { SaveFilterModal } from './SaveFilterModal'

// ────────── Main Component ──────────

export function MultiFilter({
  availableLabels,
  availableTradingSystems,
  labelValuesMap,
  value,
  onChange,
  onSaveFilter,
  onApplyFilter,
  onApplySavedFilter,
  onDeleteFilter,
  onMaxLabelsError,
  storageKey,
  maxLabels,
  cubeLabels,
  disableLabelsOnly,
  hideButtons,
}: MultiFilterProps) {
  // Защита от undefined полей в value
  const filterValue = useMemo(() => ({
    parameters: value.parameters || {},
    tsName: value.tsName,
    executionIDs: value.executionIDs || [],
  }), [value])

  // ── Хуки ──
  const labelAutocomplete = useLabelAutocomplete({
    availableLabels,
    labelValuesMap,
    filterValue,
    maxLabels,
    disableLabelsOnly,
  })

  const dateFrom = useDateMultiselect({ direction: 'from', labelValuesMap, filterValue, onChange })
  const dateTo = useDateMultiselect({ direction: 'to', labelValuesMap, filterValue, onChange })

  const tsAutocomplete = useTsAutocomplete({ filterValue, onChange })
  const executionId = useExecutionId({ filterValue, onChange })

  const savedFilters = useSavedFilters({ storageKey, filterValue, cubeLabels, onSaveFilter, onDeleteFilter })

  const [showStandardFilters, setShowStandardFilters] = useState(false)
  const scenarioFilters = useScenarioFilters({ enabled: showStandardFilters })

  // Группируем parameters по имени параметра
  const groupedParameters = useMemo(() => {
    return Object.entries(filterValue.parameters).map(([label, values]) => ({
      label,
      values: (values as (string | number | boolean)[]).join(','),
      original: values as string[],
    }))
  }, [filterValue.parameters])

  // ── Добавление фильтра ТС ──
  const handleAddTsFilter = useCallback(() => {
    if (tsAutocomplete.tsSearch.trim() && onApplyFilter) {
      onApplyFilter({ ...filterValue, tsName: tsAutocomplete.tsSearch.trim() })
      tsAutocomplete.setTsSearch('')
      return true
    }
    return false
  }, [filterValue, onApplyFilter, tsAutocomplete.tsSearch, tsAutocomplete.setTsSearch])

  // ── Добавление фильтра Execution ID ──
  const handleAddExecutionIdFilter = useCallback(() => {
    if (executionId.executionIDSearch.trim() && onApplyFilter) {
      if (!filterValue.executionIDs.includes(executionId.executionIDSearch.trim())) {
        onApplyFilter({ ...filterValue, executionIDs: [...filterValue.executionIDs, executionId.executionIDSearch.trim()] })
      }
      executionId.setExecutionIDSearch('')
      return true
    }
    return false
  }, [filterValue, onApplyFilter, executionId.executionIDSearch, executionId.setExecutionIDSearch])

  // ── Добавление фильтра по метке ──
  const handleAddLabelFilter = useCallback(() => {
    if (!labelAutocomplete.selectedLabel) return false

    const manualValue = labelAutocomplete.labelValue.trim()
    const newValues = manualValue ? [manualValue] : [...labelAutocomplete.selectedValues]

    // Проверка maxLabels: блокируем добавление нового параметра при превышении лимита
    //const isNewParam = !filterValue.parameters[labelAutocomplete.selectedLabel]
    //if (maxLabels !== undefined && isNewParam && Object.keys(filterValue.parameters).length >= maxLabels) {
    //  onMaxLabelsError?.(`Максимальное количество параметров: ${maxLabels}`)
    //  return true
    //}

    // Если отключены метки без значений - не добавляем (кроме date_from и date_to)
    const allowsEmpty = labelAutocomplete.selectedLabel === 'date_from' || labelAutocomplete.selectedLabel === 'date_to'
    if (disableLabelsOnly && newValues.length === 0 && !allowsEmpty) {
      return true
    }

    // Если разрешены пустые значения и нет выбранных - создаём пустой массив
    let finalValues = (newValues.length === 0 && allowsEmpty) ? [] : newValues

    // Фильтруем: убираем пустые значения и преобразуем в правильные типы
    const validNewValues = finalValues
      .filter(v => v !== null && v !== undefined && String(v).trim() !== '')
      .map(v => {
        if (v === null || v === undefined) return v
        if (v === 'true') return true
        if (v === 'false') return false
        const num = parseFloat(v)
        if (!isNaN(num) && String(num) === v) {
          return num
        }
        return v
      })

    if (validNewValues.length === 0 && finalValues.length === 0) {
      if (!allowsEmpty) {
        finalValues = []
      }
    }

    const newValuesForLabel = validNewValues.length > 0 ? validNewValues : finalValues
    const existingValues = filterValue.parameters[labelAutocomplete.selectedLabel]

    if (existingValues !== undefined && newValuesForLabel.length === existingValues.length &&
        newValuesForLabel.every((v, i) => v === existingValues[i])) {
      labelAutocomplete.resetLabelState()
      return true
    }

    const newState = {
      ...filterValue,
      parameters: {
        ...filterValue.parameters,
        [labelAutocomplete.selectedLabel]: newValuesForLabel,
      },
    }
    onChange(newState)
    labelAutocomplete.resetLabelState()
    return true
  }, [labelAutocomplete.selectedLabel, labelAutocomplete.labelValue, labelAutocomplete.selectedValues,
      filterValue, disableLabelsOnly, onChange, maxLabels])

  // ── Главный обработчик добавления фильтра ──
  const handleAddFilter = useCallback(() => {
    if (handleAddTsFilter()) return
    if (handleAddExecutionIdFilter()) return
    handleAddLabelFilter()
  }, [handleAddTsFilter, handleAddExecutionIdFilter, handleAddLabelFilter])

  useEnterHandler(handleAddFilter)

  // ── Применение сохранённого фильтра ──
  const handleApplySavedFilter = (filter: SavedFilter) => {
    let parameters = filter.parameters
    if (maxLabels !== undefined && Object.keys(parameters).length > maxLabels) {
      const entries = Object.entries(parameters).slice(0, maxLabels)
      parameters = Object.fromEntries(entries)
    }
    const filterState: LabelFilterState = {
      parameters,
      tsName: filter.tsName,
      executionIDs: filter.executionIDs,
    }
    if (onApplySavedFilter) {
      onApplySavedFilter(filterState, filter.cubeLabels)
    } else if (onApplyFilter) {
      onApplyFilter(filterState)
    }
    savedFilters.setShowSavedDropdown(false)
  }

  // ── Props для модалки кастомных фильтров ──
  const savedFiltersModalProps = {
    show: savedFilters.showSavedDropdown,
    onClose: () => savedFilters.setShowSavedDropdown(false),
    savedFilters: savedFilters.allSavedFilters,
    expandedFilters: savedFilters.expandedFilters,
    editingFilterId: savedFilters.editingFilterId,
    editingFilterName: savedFilters.editingFilterName,
    storageKey,
    onToggleFilterExpand: savedFilters.toggleFilterExpand,
    onApplyFilter: handleApplySavedFilter,
    onDeleteFilter: savedFilters.handleDeleteFilter,
    onStartEdit: savedFilters.handleStartEdit,
    onSaveEdit: savedFilters.handleSaveEdit,
    onCancelEdit: savedFilters.handleCancelEdit,
    onEditingFilterNameChange: savedFilters.setEditingFilterName,
  }

  // ── Применение стандартного фильтра ──
  const handleApplyStandardFilter = (sf: {name: string; trading_system: string; parameters: {name: string; type: string; values?: string[]}[]}) => {
    const parameters: Record<string, (string | number | boolean)[]> = {}
    sf.parameters.forEach(p => {
      if (p.type === 'label') {
        parameters[p.name] = []
      } else if (p.type === 'label_value' && p.values) {
        parameters[p.name] = p.values
      }
    })
    const finalParams = maxLabels !== undefined && Object.keys(parameters).length > maxLabels
      ? Object.fromEntries(Object.entries(parameters).slice(0, maxLabels))
      : parameters
    onChange({
      parameters: finalParams,
      tsName: sf.trading_system,
      executionIDs: [],
    })
    setShowStandardFilters(false)
  }

  // ── Удаление параметра ──
  const handleRemoveParameter = (paramName: string) => {
    const newParams = { ...filterValue.parameters }
    delete newParams[paramName]
    onChange({
      ...filterValue,
      parameters: newParams,
    })
  }

  // ── Редактирование параметра через клик по чипу ──
  const handleEditParameter = (label: string) => {
    labelAutocomplete.handleSelectLabel(label)
  }

  // Флаг отключения кнопки "Добавить"
  const isAddButtonDisabled = !executionId.executionIDSearch.trim() && !tsAutocomplete.tsSearch.trim() && labelAutocomplete.isLabelAddDisabled

  return (
    <div className="label-filter">
      {!hideButtons && (
        <div className="filter-buttons-inline">
          <button
            type="button"
            className="filter-btn"
            onClick={() => setShowStandardFilters(true)}
          >
            Стандартные фильтры
          </button>
          {onApplyFilter && (
            <div className="saved-filter-dropdown-container" onClick={(e) => e.stopPropagation()}>
              <button type="button" className="saved-filter-btn" onClick={(e) => {
                e.stopPropagation()
                savedFilters.setShowSavedDropdown(true)
              }}>
                Кастомные фильтры
              </button>
              <SavedFiltersModal {...savedFiltersModalProps} />
            </div>
          )}
        </div>
      )}

      <StandardFiltersModal
        show={showStandardFilters}
        onClose={() => setShowStandardFilters(false)}
        standardFilters={scenarioFilters.data ?? []}
        loading={scenarioFilters.isFetching}
        expandedFilters={savedFilters.expandedFilters}
        onToggleFilterExpand={savedFilters.toggleFilterExpand}
        onApplyStandardFilter={handleApplyStandardFilter}
      />

      <div className="label-filter-inputs">
        {(availableTradingSystems && availableTradingSystems.length > 0) && (
          <TsAutocomplete
            availableTradingSystems={availableTradingSystems}
            tsSearch={tsAutocomplete.tsSearch}
            showTsDropdown={tsAutocomplete.showTsDropdown}
            filterValue={filterValue}
            onSelect={tsAutocomplete.handleSelectTS}
            onRemove={tsAutocomplete.handleRemoveTS}
            onSearchChange={tsAutocomplete.setTsSearch}
            onShowDropdown={tsAutocomplete.setShowTsDropdown}
          />
        )}

        <ExecutionIdInput
          executionIDSearch={executionId.executionIDSearch}
          onSearchChange={executionId.setExecutionIDSearch}
          onShowDropdown={() => {}}
        />

        <DateMultiselect
          direction="from"
          searchValue={dateFrom.searchValue}
          showDropdown={dateFrom.showDropdown}
          selectedDates={dateFrom.selectedDates}
          filteredDates={dateFrom.filteredDates}
          onSearchChange={dateFrom.onSearchChange}
          onShowDropdown={dateFrom.onShowDropdown}
          onSelectDate={dateFrom.onSelectDate}
          onApply={dateFrom.onApply}
        />

        <DateMultiselect
          direction="to"
          searchValue={dateTo.searchValue}
          showDropdown={dateTo.showDropdown}
          selectedDates={dateTo.selectedDates}
          filteredDates={dateTo.filteredDates}
          onSearchChange={dateTo.onSearchChange}
          onShowDropdown={dateTo.onShowDropdown}
          onSelectDate={dateTo.onSelectDate}
          onApply={dateTo.onApply}
        />

        <LabelAutocomplete
          availableLabels={availableLabels}
          labelSearch={labelAutocomplete.labelSearch}
          selectedLabel={labelAutocomplete.selectedLabel}
          showLabelDropdown={labelAutocomplete.showLabelDropdown}
          showLabelValueDropdown={labelAutocomplete.showLabelValueDropdown}
          labelValue={labelAutocomplete.labelValue}
          filteredLabelValues={labelAutocomplete.filteredLabelValues}
          selectedValues={labelAutocomplete.selectedValues}
          onLabelSearchChange={labelAutocomplete.handleLabelSearchChange}
          onShowLabelDropdown={labelAutocomplete.setShowLabelDropdown}
          onShowLabelValueDropdown={labelAutocomplete.setShowLabelValueDropdown}
          onSelectLabel={labelAutocomplete.handleSelectLabel}
          onLabelValueChange={labelAutocomplete.setLabelValue}
          onToggleLabelValue={labelAutocomplete.handleToggleLabelValue}
          onAddFilter={handleAddFilter}
          isAddButtonDisabled={isAddButtonDisabled}
          onSaveFilter={onSaveFilter}
          onShowSaveModal={savedFilters.setShowSaveModal}
        />
      </div>

      <SaveFilterModal
        show={savedFilters.showSaveModal}
        onClose={() => savedFilters.setShowSaveModal(false)}
        saveName={savedFilters.saveName}
        onNameChange={savedFilters.setSaveName}
        onSave={savedFilters.handleSaveNewFilter}
      />

      <FilterChips
        groupedParameters={groupedParameters}
        executionIDs={filterValue.executionIDs}
        onRemoveParameter={handleRemoveParameter}
        onRemoveExecutionID={executionId.handleRemoveExecutionID}
        onEditParameter={handleEditParameter}
      />
    </div>
  )
}