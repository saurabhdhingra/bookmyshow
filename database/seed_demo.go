package database

import (
	"time"

	"github.com/yourusername/bookmyshow/models"
	"gorm.io/gorm"
)

// SeedDemoContent populates the database with a small, realistic catalogue of
// movies, theaters, seats and showtimes the first time the app runs. It is a
// no-op once any movie exists, so it is safe to call on every boot.
func SeedDemoContent(db *gorm.DB) error {
	var movieCount int64
	db.Model(&models.Movie{}).Count(&movieCount)
	if movieCount > 0 {
		return nil
	}

	// --- Genres ---
	genreNames := []string{"Action", "Drama", "Sci-Fi", "Thriller", "Comedy", "Animation"}
	genres := make(map[string]models.Genre)
	for _, name := range genreNames {
		g := models.Genre{Name: name}
		if err := db.Create(&g).Error; err != nil {
			return err
		}
		genres[name] = g
	}

	// --- Movies ---
	type movieSeed struct {
		title, desc string
		duration    int
		genres      []string
	}
	movieSeeds := []movieSeed{
		{"Nebula Drift", "A stranded pilot races to repair her ship before a collapsing star swallows the system.", 142, []string{"Sci-Fi", "Thriller"}},
		{"The Last Monsoon", "Two estranged siblings reunite in their flooded childhood town to settle an old score.", 118, []string{"Drama"}},
		{"Midnight Circuit", "A getaway driver with a photographic memory is pulled into one final, impossible heist.", 127, []string{"Action", "Thriller"}},
		{"Paper Lanterns", "A gentle animated tale of a lamplighter who keeps a whole city's dreams alight.", 96, []string{"Animation", "Drama"}},
		{"Deadpan", "A failing stand-up comedian accidentally becomes the city's most unlikely hero.", 104, []string{"Comedy", "Action"}},
		{"Signal Lost", "When every phone in the country goes dark, one engineer discovers who's listening.", 133, []string{"Sci-Fi", "Thriller"}},
		{"Saltwater", "A coastal town's quiet summer turns when a diver surfaces with a century-old secret.", 111, []string{"Drama", "Thriller"}},
		{"Overclocked", "In a city run by algorithms, a courier glitches the system and becomes its most wanted.", 121, []string{"Action", "Sci-Fi"}},
	}

	var movies []models.Movie
	for _, m := range movieSeeds {
		g := make([]models.Genre, 0, len(m.genres))
		for _, name := range m.genres {
			g = append(g, genres[name])
		}
		movie := models.Movie{
			Title:       m.title,
			Description: m.desc,
			Duration:    m.duration,
			Genres:      g,
		}
		if err := db.Create(&movie).Error; err != nil {
			return err
		}
		movies = append(movies, movie)
	}

	// --- Theaters, screens, seats ---
	theaterSeeds := []struct {
		name, address string
		screens       []string
	}{
		{"Aurora Cinemas", "12 Marine Drive, Mumbai", []string{"Screen 1", "Screen 2"}},
		{"Starlight Multiplex", "88 MG Road, Bengaluru", []string{"Audi A"}},
	}

	var screens []models.Screen
	for _, t := range theaterSeeds {
		theater := models.Theater{Name: t.name, Address: t.address}
		if err := db.Create(&theater).Error; err != nil {
			return err
		}
		for _, sName := range t.screens {
			screen := models.Screen{Name: sName, TheaterID: theater.ID}
			if err := db.Create(&screen).Error; err != nil {
				return err
			}
			// 6 rows (A-F) x 10 seats
			for _, row := range []string{"A", "B", "C", "D", "E", "F"} {
				for n := 1; n <= 10; n++ {
					seat := models.Seat{Row: row, Number: n, ScreenID: screen.ID}
					if err := db.Create(&seat).Error; err != nil {
						return err
					}
				}
			}
			screens = append(screens, screen)
		}
	}

	// --- Showtimes ---
	// Anchor to the start of tomorrow so every slot is comfortably in the
	// future, then spread each movie across screens over the next three days.
	now := time.Now()
	tomorrow := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, 1)
	dayOffsets := []int{0, 1, 2}
	hours := []int{10, 14, 19} // matinee, afternoon, evening
	prices := []float64{220, 260, 300}

	for i, movie := range movies {
		screen := screens[i%len(screens)]
		for d, dayOffset := range dayOffsets {
			hour := hours[(i+d)%len(hours)]
			start := tomorrow.AddDate(0, 0, dayOffset).Add(time.Duration(hour) * time.Hour)
			end := start.Add(time.Duration(movie.Duration) * time.Minute)
			showtime := models.Showtime{
				MovieID:   movie.ID,
				ScreenID:  screen.ID,
				StartTime: start,
				EndTime:   end,
				Price:     prices[(i+d)%len(prices)],
			}
			if err := db.Create(&showtime).Error; err != nil {
				return err
			}
		}
	}

	return nil
}
