from aiogram import Router, F, types
from aiogram.fsm.context import FSMContext

from data import keyboards, states, utils
from modules import db, logger


router = Router()


@router.callback_query(F.data.startswith("delpairs_bk_"), states.DelPairs.waiting_bookmaker1)
async def waiting_bookmaker1(callback: types.CallbackQuery, state: FSMContext):
	bookmaker1 = callback.data.split("_")[-1]
	await state.update_data({
		"bookmaker1": bookmaker1
	})
	await state.set_state(states.DelPairs.waiting_bookmaker2)

	bookmakers = db.get_bookmakers()
	await callback.message.edit_text(
		f"{bookmaker1} - Букмекер2\n\n"
		"Выбери второго букмекера:",
		reply_markup=keyboards.delpairs_bookmaker_keyboard(bookmakers),
		parse_mode="None"
	)


@router.callback_query(F.data.startswith("delpairs_bk_"), states.DelPairs.waiting_bookmaker2)
async def waiting_bookmaker2(callback: types.CallbackQuery, state: FSMContext):
	data = await state.get_data()
	bookmaker1 = data.get("bookmaker1")
	bookmaker2 = callback.data.split("_")[-1]
	await state.update_data({
		"bookmaker2": bookmaker2
	})
	await state.set_state(states.DelPairs.waiting_mode)

	await callback.message.edit_text(
		f"{bookmaker1} - {bookmaker2}\n\n"
		"Удаляем пару лиги или команды?",
		reply_markup=keyboards.delpairs_mode_keyboard(),
		parse_mode="None"
	)


@router.callback_query(F.data.startswith("delpairs_mode_"), states.DelPairs.waiting_mode)
async def waiting_mode(callback: types.CallbackQuery, state: FSMContext):
	data = await state.get_data()
	bookmaker1 = data.get("bookmaker1")
	bookmaker2 = data.get("bookmaker2")
	mode = callback.data.split("_")[-1]
	await state.update_data({
		"mode": mode
	})

	await state.set_state(states.DelPairs.waiting_search_part)

	await callback.message.edit_text(
		f"{bookmaker1} - {bookmaker2}\n\n"
		f"Поиск пары {'лиги' if mode == 'leagues' else 'команды'}... введи название",
		reply_markup=keyboards.delpairs_cancel_keyboard(),
		parse_mode="None"
	)


@router.message(states.DelPairs.waiting_search_part)
async def waiting_search_part(message: types.Message, state: FSMContext):
	data = await state.get_data()
	mode = data.get("mode")
	bookmaker1 = data.get("bookmaker1")
	bookmaker2 = data.get("bookmaker2")

	if mode == "leagues":
		leagues = db.find_league_pairs_by_name_and_bookmakers(message.text, bookmaker1, bookmaker2)
		keyboard = keyboards.delpairs_league_pairs(leagues)
		await state.update_data({
			"leagues": leagues
		})

	else:
		teams = db.find_team_pairs_by_name_and_bookmakers(message.text, bookmaker1, bookmaker2)
		keyboard = keyboards.delpairs_team_pairs(teams)
		await state.update_data({
			"teams": teams
		})

	await state.set_state(states.DelPairs.waiting_choosen)

	await message.answer(
		f"{bookmaker1} - {bookmaker2}\n\n"
		f"По запросу '{message.text}' найдено:",
		reply_markup=keyboard,
		parse_mode="None"
	)


@router.callback_query(F.data.startswith("delpairs_del_"), states.DelPairs.waiting_choosen)
async def del_pair(callback: types.CallbackQuery, state: FSMContext):
	data = await state.get_data()
	mode = data.get("mode")
	bookmaker1 = data.get("bookmaker1")
	bookmaker2 = data.get("bookmaker2")

	was_deleted = ""
	pair_id = callback.data.split("_")[-1]
	await state.update_data({
		"pair_id": pair_id
	})

	if mode == "leagues":
		league = await utils.get_league_pair(int(pair_id), data.get("leagues"))
		was_deleted = f"{league.league_name1} - {league.league_name2}"
		await state.update_data({
			"name1": league.league_name1,
			"name2": league.league_name2,
		})

	elif mode == "teams":
		team = await utils.get_team_pair(pair_id, data.get("teams"))
		was_deleted = f"{team.team_name1} - {team.team_name2}"
		await state.update_data({
			"name1": team.team_name1,
			"name2": team.team_name2,
		})

	await state.set_state(states.DelPairs.waiting_confirm)

	await callback.message.edit_text(
		f"{bookmaker1} - {bookmaker2}\n\n"
		f"Удалить пару {was_deleted}?",
		reply_markup=keyboards.delpairs_confirm_keyboard(),
		parse_mode="None"
	)


@router.callback_query(F.data.startswith("delpairs_confirm_"), states.DelPairs.waiting_confirm)
async def waiting_confirm(callback: types.CallbackQuery, state: FSMContext):
	data = await state.get_data()
	mode = data.get("mode")
	bookmaker1 = data.get("bookmaker1")
	bookmaker2 = data.get("bookmaker2")
	name1 = data.get("name1")
	name2 = data.get("name2")
	pair_id = data.get("pair_id")

	confirm = callback.data.split("_")[-1]

	if confirm == "yes":
		if mode == "leagues":
			db.delete_league_pair(pair_id)
			logger.log_action(callback.from_user.id, f"Удалил пару лиг {name1} - {name2} ({bookmaker1}-{bookmaker2})")

		elif mode == "teams":
			db.delete_team_pair(pair_id)
			logger.log_action(callback.from_user.id, f"Удалил пару команд {name1} - {name2} ({bookmaker1}-{bookmaker2})")

		await callback.answer("Пара успешно удалена")

	else:
		await callback.answer("Удаление пары отменено")

	await state.clear()
	await callback.message.delete()


@router.callback_query(F.data == "delpairs_cancel")
async def cancel(callback: types.CallbackQuery, state: FSMContext):
	await state.clear()
	await callback.answer("Удаление пары отменено")
	await callback.message.delete()
