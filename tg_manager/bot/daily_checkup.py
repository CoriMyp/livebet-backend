from aiogram import Router, F, types
from aiogram.filters import Command
from config import MAIN_GROUP
from data import utils, messages
from modules import db, logger

router = Router()


@router.message(Command("daily_checkup"))
async def daily_checkup(message: types.Message):
	current_employee = db.get_employee(message.from_user.id)
	if current_employee and not current_employee.can_manage_bets:
		return

	logger.log_action(message.from_user.id, "Запустил проверку ставок")

	await utils.checkup_bets(message.chat.id)


@router.callback_query(F.data.startswith("bet_results_"))
async def bet_results(callback: types.CallbackQuery):
	current_employee = db.get_employee(callback.from_user.id)
	if current_employee and not current_employee.can_manage_bets:
		return

	action = callback.data.split("_")[2]
	bet_key_outcome = callback.data.split("_")[-1]

	if action == "delete":
		db.delete_bet(bet_key_outcome)
		await callback.message.edit_text("Ставка удалена")
		logger.log_action(callback.from_user.id, f"Удалил ставку {bet_key_outcome}")
		return

	bet = db.get_bet_by_key_outcome(bet_key_outcome)
	bet_sum = bet.data["sum"]
	bet_coef = bet.data["coef"]
	bet_roi = bet.data["pair"]["outcome"]["roi"]

	ev_profit = bet_sum * bet_roi / 100
	real_profit = 0

	if action == "win":
		real_profit = bet_sum * (bet_coef - 1)
		logger.log_action(callback.from_user.id, f"Ставка {bet_key_outcome} выиграла")

	elif action == "lose":
		real_profit = -bet_sum
		logger.log_action(callback.from_user.id, f"Ставка {bet_key_outcome} проиграла")

	elif action == "refund":
		real_profit = 0
		logger.log_action(callback.from_user.id, f"Ставка {bet_key_outcome} возвращена")

	db.update_bet_result(bet_key_outcome, ev_profit, real_profit)

	await callback.message.edit_text(
		f"Ставка `{bet.key_outcome}`\n"
		f"Исход: `{bet.correct_data['outcome']}`\n"
		f"ROI: `{bet.correct_data['roi']}`\n\n"

		f"Кэф {bet.correct_data['first']['bookmaker']}: `{bet.correct_data['first']['score']}`\n"
		f"Кэф {bet.correct_data['second']['bookmaker']}: `{bet.correct_data['second']['score']}`\n\n"

		f"Результат {action}\n"
		f"Профит: `{real_profit}`"
	)


@router.callback_query(F.data == "daily_checkup_confirm")
async def daily_checkup_confirm(callback: types.CallbackQuery):
	current_employee = db.get_employee(callback.from_user.id)
	if current_employee and not current_employee.can_manage_bets:
		return

	text = callback.message.caption.replace(
		"Подтвердите всё ли верно",
		f"Подтверждено by {current_employee.name}"
	)

	logger.log_action(callback.from_user.id, "Подтвердил проверку ставок")

	await callback.message.edit_caption(
		inline_message_id=callback.inline_message_id,
		caption=utils.wrap_numbers(text)
	)


@router.message(Command("edit"))
async def edit_bets(message: types.Message):
	current_employee = db.get_employee(message.from_user.id)
	if current_employee and not current_employee.can_manage_bets:
		return

	bet_key_outcome = message.text.split(" ")[1]

	bet = db.get_bet_by_key_outcome(bet_key_outcome)

	if not bet:
		await message.answer("Ставка не найдена")
		return

	await messages.send_not_completed_bets(message.chat.id, [bet])

