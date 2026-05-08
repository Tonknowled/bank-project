// Создание карты
func createCardHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req struct {
		AccountID int `json:"account_id"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.AccountID == 0 {
		http.Error(w, "account_id обязателен", http.StatusBadRequest)
		return
	}

	cardService := service.NewCardService(db, []byte("hmac_secret_key"))
	card, err := cardService.CreateCard(req.AccountID, userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	json.NewEncoder(w).Encode(card)
}

// Получение карт пользователя
func getMyCardsHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	cardService := service.NewCardService(db, []byte("hmac_secret_key"))
	cards, err := cardService.GetUserCards(userID)
	if err != nil {
		http.Error(w, "Ошибка получения карт", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(cards)
}