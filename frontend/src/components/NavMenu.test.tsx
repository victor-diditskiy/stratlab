import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { NavMenu } from './NavMenu'

function setup(initialEntries?: string[]) {
  return render(
    <MemoryRouter initialEntries={initialEntries || ['/']}>
      <NavMenu />
    </MemoryRouter>,
  )
}

describe('NavMenu', () => {
  it('рендерит все пункты меню', () => {
    setup()
    expect(screen.getByText('Главная')).toBeInTheDocument()
    expect(screen.getByText('Прогоны')).toBeInTheDocument()
    expect(screen.getByText('Отчеты')).toBeInTheDocument()
    expect(screen.getByText('Аналитика')).toBeInTheDocument()
    expect(screen.getByText('Сравнение отчетов')).toBeInTheDocument()
    expect(screen.getByText('Куб данных')).toBeInTheDocument()
    expect(screen.getByText('3D Scatter Plot')).toBeInTheDocument()
    expect(screen.getByText('Графики')).toBeInTheDocument()
  })

  it('рендерит правильное количество ссылок', () => {
    setup()
    const links = screen.getAllByRole('link')
    expect(links).toHaveLength(8)
  })

  it('без URL-параметров ссылки содержат только путь', () => {
    setup()
    expect(screen.getByText('Прогоны').closest('a')).toHaveAttribute('href', '/executions')
    expect(screen.getByText('Отчеты').closest('a')).toHaveAttribute('href', '/reports')
    expect(screen.getByText('Главная').closest('a')).toHaveAttribute('href', '/')
  })

  it('с URL-параметрами ссылки содержат search-строку', () => {
    setup(['/reports?parameters=%7B%22ticker%22%3A%5B%22SBER%22%5D%7D&ts_name=momentum'])

    // Все ссылки должны содержать search-строку
    expect(screen.getByText('Прогоны').closest('a'))
      .toHaveAttribute('href', '/executions?parameters=%7B%22ticker%22%3A%5B%22SBER%22%5D%7D&ts_name=momentum')
    expect(screen.getByText('Отчеты').closest('a'))
      .toHaveAttribute('href', '/reports?parameters=%7B%22ticker%22%3A%5B%22SBER%22%5D%7D&ts_name=momentum')
    expect(screen.getByText('Куб данных').closest('a'))
      .toHaveAttribute('href', '/analytics/cube?parameters=%7B%22ticker%22%3A%5B%22SBER%22%5D%7D&ts_name=momentum')
    expect(screen.getByText('Главная').closest('a'))
      .toHaveAttribute('href', '/?parameters=%7B%22ticker%22%3A%5B%22SBER%22%5D%7D&ts_name=momentum')
  })

  it('с URL-параметрами links с вложенными путями не ломаются', () => {
    setup(['/analytics/cube?parameters=%7B%22window%22%3A%5B%2220%22%5D%7D'])

    // Вложенные пути с параметрами
    expect(screen.getByText('Куб данных').closest('a'))
      .toHaveAttribute('href', '/analytics/cube?parameters=%7B%22window%22%3A%5B%2220%22%5D%7D')
    expect(screen.getByText('Сравнение отчетов').closest('a'))
      .toHaveAttribute('href', '/analytics/comparison?parameters=%7B%22window%22%3A%5B%2220%22%5D%7D')
  })

  it('не добавляет ?search при пустом searchString', () => {
    setup(['/'])

    const links = screen.getAllByRole('link')
    links.forEach(link => {
      expect(link.getAttribute('href')).not.toContain('?')
    })
  })

  it('sub-nav пункты имеют класс sub-nav', () => {
    setup()

    // Находим ссылки и проверяем классы
    const comparisonLink = screen.getByText('Сравнение отчетов').closest('a')
    const cubeLink = screen.getByText('Куб данных').closest('a')
    const scatterLink = screen.getByText('3D Scatter Plot').closest('a')
    const executionsLink = screen.getByText('Прогоны').closest('a')

    expect(comparisonLink).toHaveClass('sub-nav')
    expect(cubeLink).toHaveClass('sub-nav')
    expect(scatterLink).toHaveClass('sub-nav')
    expect(executionsLink).not.toHaveClass('sub-nav')
  })

  it('не ломается при множественных параметрах в URL', () => {
    setup(['/executions?parameters=%7B%22ticker%22%3A%5B%22SBER%22%5D%7D&execution_id=exec-123&cube_labels=a&cube_labels=b&cube_labels=c'])

    // Должен корректно передать все параметры (включая page-specific)
    const href = screen.getByText('Отчеты').closest('a')?.getAttribute('href')
    expect(href).toContain('parameters=%7B%22ticker%22%3A%5B%22SBER%22%5D%7D')
    expect(href).toContain('execution_id=exec-123')
    expect(href).toContain('cube_labels=a&cube_labels=b&cube_labels=c')
  })

  it('работает с разными initialEntries страниц', () => {
    // Тест со страницы сравнения
    const { unmount } = setup(['/analytics/comparison?ts_name=momentum'])
    expect(screen.getByText('Прогоны').closest('a'))
      .toHaveAttribute('href', '/executions?ts_name=momentum')

    unmount()

    // Тест с другой страницы
    setup(['/analytics/cube/scatter?parameters=%7B%22period%22%3A%5B%2250%22%5D%7D'])
    expect(screen.getByText('Отчеты').closest('a'))
      .toHaveAttribute('href', '/reports?parameters=%7B%22period%22%3A%5B%2250%22%5D%7D')
  })
})
