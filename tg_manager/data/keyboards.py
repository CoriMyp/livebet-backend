from aiogram.types import (
	InlineKeyboardMarkup as InKeyboard,
	InlineKeyboardButton as InButton,
	ReplyKeyboardMarkup as Keyboard,
	KeyboardButton as Button,
	ReplyKeyboardRemove as RemoveKeyboard
)


# USER ACCEPT BLOCK KEYBOARD
def accept_block_user_keyboard(user_id: int):
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Принять", callback_data=f"accept_user_{user_id}"),
			 InButton(text="Заблокировать", callback_data=f"block_user_{user_id}")
			]
		]
	)


# MENU KEYBOARD
def menu_keyboard(employee):
	return Keyboard(
		  keyboard=[
			  [Button(text="Сотрудники"), Button(text="Ожидающие")] if employee.is_admin else [],
			  [Button(text="Логи"), Button(text="Статистика")] if employee.is_admin else [],

			  [Button(text="Ссылки")],
			  [Button(text="Удалить пару")]
		  ],
		  resize_keyboard=True
	 )


# EMPLOYEES CONTROL KEYBOARDS
def employees_keyboard(employees):
	keyboard = []

	for i in range(0, len(employees), 3):
		row = employees[i:i+3]
		keyboard_row = [
			InButton(
				text=f" {employee.name} ",
				callback_data=f"employee_{employee.user_id}"
			)
			for employee in row
		]
		keyboard.append(keyboard_row)

	return InKeyboard(inline_keyboard=keyboard)


def employee_control_keyboard(employee):
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Изменить имя", callback_data=f"change_name_{employee.user_id}"),

			InButton(
				text=f"{'Снять админку' if employee.is_admin else 'Сделать админом'}",
				callback_data=f"change_admin_{employee.user_id}"
			)],

			[InButton(text=f"Проверять ставки: {'Да' if employee.can_manage_bets else 'Нет'}", callback_data=f"change_bets_{employee.user_id}")],
			[InButton(text=f"Кол-во удалений лиг/команд: {employee.daily_deletions}", callback_data=f"change_deletions_{employee.user_id}")],

			[InButton(text="Удалить сотрудника", callback_data=f"change_delete_{employee.user_id}"),
			 InButton(text="Подтвердить", callback_data=f"change_done_{employee.user_id}")],
		]
	)


def delete_employee_keyboard(employee):
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Удалить", callback_data=f"delete_employee_{employee.user_id}"),
			 InButton(text="Заблокировать", callback_data=f"block_employee_{employee.user_id}")],

			[InButton(text="Отмена", callback_data=f"employee_{employee.user_id}")],
		]
	)


def choose_deletions_keyboard(employee):
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="-10", callback_data=f"deletions_sub_10_{employee.user_id}"),
			 InButton(text="-1", callback_data=f"deletions_sub_1_{employee.user_id}"),

			InButton(text=f"{employee.daily_deletions}", callback_data=f"deletions_current_{employee.user_id}"),

			InButton(text="+1", callback_data=f"deletions_add_1_{employee.user_id}"),
			 InButton(text="+10", callback_data=f"deletions_add_10_{employee.user_id}")],

			[InButton(text="Подтвердить", callback_data=f"deletions_done_{employee.user_id}")]
		]
	)


def cancel_waiting_name_keyboard():
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Отмена", callback_data=f"cancel_waiting_name")]
		]
	)


# DELPAIRS KEYBOARDS
def delpairs_bookmaker_keyboard(bookmakers: list[str]):
	keyboard = []

	for i in range(0, len(bookmakers), 3):
		row = bookmakers[i:i+3]
		keyboard_row = [
			InButton(
				text=f" {bookmaker} ",
				callback_data=f"delpairs_bk_{bookmaker}"
			)
			for bookmaker in row
		]
		keyboard.append(keyboard_row)

	keyboard.append([InButton(text="Отмена", callback_data=f"delpairs_cancel")])
	return InKeyboard(inline_keyboard=keyboard)


def delpairs_mode_keyboard():
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Лиги", callback_data=f"delpairs_mode_leagues"),
			 InButton(text="Команды", callback_data=f"delpairs_mode_teams")],

			[InButton(text="Отмена", callback_data=f"delpairs_cancel")]
		]
	)


def delpairs_league_pairs(leagues):
	return InKeyboard(
		inline_keyboard=[
			[InButton(text=f" {league.league_name1} - {league.league_name2} ", callback_data=f"delpairs_del_{league.id}") for league in leagues]
		]
	)


def delpairs_team_pairs(teams):
	return InKeyboard(
		inline_keyboard=[
			[InButton(text=f" {team.team_name1} - {team.team_name2} ", callback_data=f"delpairs_del_{team.uuid}") for team in teams]
		]
	)


def delpairs_confirm_keyboard():
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Удалить", callback_data=f"delpairs_confirm_yes"),
			 InButton(text="Отмена", callback_data=f"delpairs_confirm_no")]
		]
	)


def delpairs_cancel_keyboard():
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Отмена", callback_data=f"delpairs_cancel")]
		]
	)


# DAILY CHECKUP BETS KEYBOARDS
def bet_results_keyboard(bet):
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Выиграла", callback_data=f"bet_results_win_{bet.key_outcome}"),
			 InButton(text="Проиграла", callback_data=f"bet_results_lose_{bet.key_outcome}"),
			 InButton(text="Возврат", callback_data=f"bet_results_refund_{bet.key_outcome}")],

			[InButton(text="Удалить", callback_data=f"bet_results_delete_{bet.key_outcome}")]
		]
	)


def daily_checkup_confirm_keyboard():
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Подтвердить", callback_data=f"daily_checkup_confirm")]
		]
	)

# LOGS KEYBOARDS
def cancel_logs_keyboard():
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Отмена", callback_data=f"cancel_logs")]
		]
	)

# BETS LOG KEYBOARDS
def bet_keyboard(bet_id: str):
	return InKeyboard(
		inline_keyboard=[
			[InButton(text="Ввести", callback_data=f"bet_input_{bet_id}"),
			InButton(text="Удалить", callback_data=f"bet_delete_{bet_id}")]
		]
	)


# STATISTIC KEYBOARDS
def statistic_menu_keyboard():
	return Keyboard(
		keyboard=[
			[Button(text="Файл тестовой статистики")],
			[Button(text="Основная статистика")]
		],
		resize_keyboard=True
	)


def statistic_filters_keyboards(bookmakers, sports):
	keyboard = [
		[InButton(text=" Лайв ", callback_data="statistic_line_live"),
		 InButton(text=" Прематч ", callback_data="statistic_line_prematch")]
	]

	keyboard.append([InButton(text=" Вид спорта ", callback_data="statistic_none")])
	for i in range(0, len(sports), 3):
		row = sports[i:i+3]
		keyboard_row = [
			InButton(
				text=f" {sports} ",
				callback_data=f"statistic_sport_{sports}"
			)
			for sports in row
		]
		keyboard.append(keyboard_row)

	keyboard.append([InButton(text=" Букмейкер ", callback_data="statistic_none")])
	for i in range(0, len(bookmakers), 3):
		row = bookmakers[i:i+3]
		keyboard_row = [
			InButton(
				text=f" {bookmaker} ",
				callback_data=f"statistic_bookmaker_{bookmaker}"
			)
			for bookmaker in row
		]
		keyboard.append(keyboard_row)

	keyboard.append([
		InButton(text="Подтвердить", callback_data="statistic_confirm"),
		InButton(text="Отмена", callback_data=f"statistic_cancel")
	])
	return InKeyboard(inline_keyboard=keyboard)


# NONE KEYBOARD
def none_keyboard():
	return RemoveKeyboard()
