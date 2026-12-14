package places

import "time"

func NewSampleStore() *MemoryStore {
	return NewMemoryStore(samplePlaces())
}

func samplePlaces() []Place {
	recent := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	older := time.Date(2026, 9, 5, 12, 0, 0, 0, time.UTC)

	return []Place{
		{ID: "5d1f0001-0000-4000-8000-000000000001", Name: "Кофейня «Зерно»", Category: CategoryCoffee, Address: "Политехническая ул., 17", Location: Coords{Lat: 60.0049, Lng: 30.3712}, DiscountsCount: 2, LastVerifiedAt: &recent, Status: StatusApproved},
		{ID: "5d1f0002-0000-4000-8000-000000000002", Name: "Кофе с собой «Пятый корпус»", Category: CategoryCoffee, Address: "ул. Хлопина, 8", Location: Coords{Lat: 60.0061, Lng: 30.3689}, DiscountsCount: 1, LastVerifiedAt: &older, Status: StatusApproved},
		{ID: "5d1f0003-0000-4000-8000-000000000003", Name: "Кофейня «Эспрессо у метро»", Category: CategoryCoffee, Address: "Политехническая ул., 33", Location: Coords{Lat: 60.0087, Lng: 30.3708}, DiscountsCount: 1, Status: StatusApproved},
		{ID: "5d1f0004-0000-4000-8000-000000000004", Name: "Столовая «Лабораторная»", Category: CategoryFood, Address: "Гражданский пр., 28", Location: Coords{Lat: 60.0036, Lng: 30.3745}, DiscountsCount: 3, LastVerifiedAt: &recent, Status: StatusApproved},
		{ID: "5d1f0005-0000-4000-8000-000000000005", Name: "Пекарня «Свежий хлеб»", Category: CategoryFood, Address: "Новороссийская ул., 12", Location: Coords{Lat: 60.0112, Lng: 30.3772}, DiscountsCount: 1, LastVerifiedAt: &recent, Status: StatusApproved},
		{ID: "5d1f0006-0000-4000-8000-000000000006", Name: "Бургерная «Семинар»", Category: CategoryFood, Address: "Гражданский пр., 41", Location: Coords{Lat: 60.0094, Lng: 30.3815}, DiscountsCount: 2, LastVerifiedAt: &older, Status: StatusApproved},
		{ID: "5d1f0007-0000-4000-8000-000000000007", Name: "Кинозал «Экран»", Category: CategoryEntertainment, Address: "пр. Науки, 14", Location: Coords{Lat: 60.0021, Lng: 30.3901}, DiscountsCount: 1, LastVerifiedAt: &recent, Status: StatusApproved},
		{ID: "5d1f0008-0000-4000-8000-000000000008", Name: "Боулинг «Страйк»", Category: CategoryEntertainment, Address: "Лесной пр., 70", Location: Coords{Lat: 60.0150, Lng: 30.3868}, DiscountsCount: 2, Status: StatusApproved},
		{ID: "5d1f0009-0000-4000-8000-000000000009", Name: "Магазин одежды «Студент»", Category: CategoryClothing, Address: "ул. Курчатова, 9", Location: Coords{Lat: 60.0079, Lng: 30.3650}, DiscountsCount: 2, LastVerifiedAt: &recent, Status: StatusApproved},
		{ID: "5d1f0010-0000-4000-8000-000000000010", Name: "Книжный магазин «Читальня»", Category: CategoryEducation, Address: "Лесной пр., 65", Location: Coords{Lat: 60.0058, Lng: 30.3790}, DiscountsCount: 1, LastVerifiedAt: &recent, Status: StatusApproved},
		{ID: "5d1f0011-0000-4000-8000-000000000011", Name: "Копицентр «Диплом»", Category: CategoryEducation, Address: "Политехническая ул., 25", Location: Coords{Lat: 60.0042, Lng: 30.3677}, DiscountsCount: 1, LastVerifiedAt: &older, Status: StatusApproved},
		{ID: "5d1f0012-0000-4000-8000-000000000012", Name: "Спортзал «Рекорд»", Category: CategorySports, Address: "Светлановский пр., 22", Location: Coords{Lat: 60.0010, Lng: 30.3640}, DiscountsCount: 2, LastVerifiedAt: &recent, Status: StatusApproved},
		{ID: "5d1f0013-0000-4000-8000-000000000013", Name: "Бассейн «Волна»", Category: CategorySports, Address: "Новороссийская ул., 20", Location: Coords{Lat: 60.0138, Lng: 30.3735}, DiscountsCount: 1, LastVerifiedAt: &recent, Status: StatusApproved},
		{ID: "5d1f0014-0000-4000-8000-000000000014", Name: "Ремонт телефонов «Сервис плюс»", Category: CategoryOther, Address: "пр. Науки, 6", Location: Coords{Lat: 60.0069, Lng: 30.3841}, DiscountsCount: 1, Status: StatusApproved},
		{ID: "5d1f0015-0000-4000-8000-000000000015", Name: "Кофейня «Новая»", Category: CategoryCoffee, Address: "Политехническая ул., 21", Location: Coords{Lat: 60.0053, Lng: 30.3731}, DiscountsCount: 1, Status: StatusPending},
		{ID: "5d1f0016-0000-4000-8000-000000000016", Name: "Столовая «Закрытая»", Category: CategoryFood, Address: "Лесной пр., 60", Location: Coords{Lat: 60.0091, Lng: 30.3694}, DiscountsCount: 1, LastVerifiedAt: &older, Status: StatusArchived},
	}
}
