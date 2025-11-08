from aiogram import Router, F, types
from aiogram.fsm.context import FSMContext

from data import keyboards, messages, states
from modules import db


router = Router()


@router.message(F.text == "Файл тестовой статистики", F.chat.type == "private")
async def statistic_file(message: types.Message):
	current_employee = db.get_employee(message.from_user.id)
	if not current_employee and not current_employee.is_admin:
		return

	await message.answer_document(
		document=types.FSInputFile("/app/statistic_file/statistic.csv"),
		reply_markup=keyboards.menu_keyboard(current_employee)
	)


@router.message(F.text == "Основная статистика", F.chat.type == "private")
async def main_statistic(message: types.Message, state: FSMContext):
	current_employee = db.get_employee(message.from_user.id)
	if not current_employee and not current_employee.is_admin:
		return

	bookmakers = db.get_bookmakers()
	sports = db.get_sports()

	filters_msg = await messages.send_statistic_filters(message, bookmakers, sports)

	await state.update_data({
		"bookmakers": bookmakers,
		"sports": sports,
		"message": filters_msg
	})

	await state.set_state(states.Statistic.waiting_filters)


@router.callback_query(F.data.startswith("statistic_line"), states.Statistic.waiting_filters)
async def statistic_filter_line(callback: types.CallbackQuery, state: FSMContext):
	data = await state.get_data()
	bookmakers = data.get("bookmakers")
	sports = data.get("sports")

	line = callback.data.split("_")[-1]
	sport = data.get("sport", "")
	bookmaker = data.get("bookmaker", "")

	if line == data.get("line"):
		await state.update_data({
			"line": None
		})
	else:
		await state.update_data({
			"line": line
		})

	await messages.update_statistic_filters(callback.message, bookmakers, sports,
	                                        line=line, sport=sport, bookmaker=bookmaker)


@router.callback_query(F.data.startswith("statistic_sport"), states.Statistic.waiting_filters)
async def statistic_filter_sport(callback: types.CallbackQuery, state: FSMContext):
	data = await state.get_data()
	bookmakers = data.get("bookmakers")
	sports = data.get("sports")

	line = data.get("line", "")
	sport = callback.data.split("_")[-1]
	bookmaker = data.get("bookmaker", "")

	if sport == data.get("sport"):
		await state.update_data({
			"sport": None
		})
	else:
		await state.update_data({
			"sport": sport
		})

	await messages.update_statistic_filters(callback.message, bookmakers, sports,
	                                        line=line, sport=sport, bookmaker=bookmaker)


@router.callback_query(F.data.startswith("statistic_bookmaker"), states.Statistic.waiting_filters)
async def statistic_filter_bookmaker(callback: types.CallbackQuery, state: FSMContext):
	data = await state.get_data()
	bookmakers = data.get("bookmakers")
	sports = data.get("sports")

	line = data.get("line", "")
	sport = data.get("sport", "")
	bookmaker = callback.data.split("_")[-1]

	if bookmaker == data.get("bookmaker"):
		await state.update_data({
			"bookmaker": None
		})
	else:
		await state.update_data({
			"bookmaker": bookmaker
		})

	await messages.update_statistic_filters(callback.message, bookmakers, sports,
	                                        line=line, sport=sport, bookmaker=bookmaker)


@router.callback_query(F.data == "statistic_confirm", states.Statistic.waiting_filters)
async def statistic_confirm(callback: types.CallbackQuery, state: FSMContext):
	current_employee = db.get_employee(callback.from_user.id)

	data = await state.get_data()
	line = data.get("line", "")
	sport = data.get("sport", "")
	bookmaker = data.get("bookmaker", "")

	is_live = line == "live"
	filter_text = ' '.join([line.capitalize(), sport, bookmaker])

	bets = db.get_bets_by_filters(is_live, sport, bookmaker)
	count_bets = len(bets)
	sum_placed, sum_profit, sum_evProfit, sum_roi = 0, 0, 0, 0

	for bet in bets:
		sum_placed += bet.data["sum"]
		sum_profit += bet.real_profit
		sum_evProfit += bet.ev_profit
		sum_roi += bet.correct_data["roi"]

	await callback.message.delete()
	await state.clear()

	await callback.message.answer(
		text=(
			f"Статистика по {count_bets} ставкам\n"
			f"Фильтр: {filter_text}\n\n"
			f"Проставлено: `{sum_placed}`\n"
			f"Профит: `{sum_profit}`\n"
			f"евПровит: `{sum_evProfit}`\n"
			f"ROI: `{sum_roi}`"
		),
		reply_markup=keyboards.menu_keyboard(current_employee)
	)

@router.callback_query(F.data == "statistic_cancel", states.Statistic.waiting_filters)
async def statistic_cancel(callback: types.CallbackQuery, state: FSMContext):
	await state.clear()
	await callback.message.delete()

	current_employee = db.get_employee(callback.from_user.id)

	await callback.message.answer(
		"Получение статистики отменено",
		reply_markup=keyboards.menu_keyboard(current_employee)
	)
