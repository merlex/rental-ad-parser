package model

// Ad описывает объявление о сдаче недвижимости
// Все поля экспортируемые для использования в других пакетах
type Ad struct {
	Link    string // Ссылка на объявление
	Title   string // Заголовок объявления
	Address string // Адрес
	Price   int    // Цена
	Square  int    // Площадь
	Floor   int    // Этаж
	Updated string // Дата обновления
}
