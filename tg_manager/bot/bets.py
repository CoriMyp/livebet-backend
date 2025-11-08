from aiogram import Router, F, types
from aiogram.filters import Command
from aiogram.fsm.context import FSMContext
from data import messages, utils, states, storage
from modules import db

router = Router()


@router.message(Command("test"))
async def test(message: types.Message):
	exit(-1)


@router.callback_query(F.data.startswith("bet_input_"))
async def input_data_waiting(callback: types.CallbackQuery, state: FSMContext):
	current_employee = db.get_employee(callback.from_user.id)
	if current_employee and not current_employee.can_manage_bets or current_employee.group_id != callback.message.chat.id:
		return

	bet_id = callback.data.replace("bet_input_", "")
	bet = storage.BETS_STORAGE.get(bet_id)

	if not bet:
		await callback.message.delete()
		return

	bet_data = bet["data"]

	await state.update_data({
		"pair": bet_data.pair,
		"bet_id": bet_id,
		"user_id": callback.from_user.id,
		"callback": callback
	})
	await state.set_state(states.InputBetData.waiting_bet_proofs)

	await messages.edit_bet(
		callback.message,
		"Отправьте чек ставки на это сообщение",
		bet_data.pair
	)


@router.message(states.InputBetData.waiting_bet_proofs, F.photo.is_not(None))
async def input_bet_proofs(message: types.Message, state: FSMContext):
	if not message.reply_to_message:
		return

	data = await state.get_data()

	pair = data.get("pair")
	user_id = data.get("user_id")
	callback = data.get("callback")

	if message.from_user.id != user_id or message.reply_to_message.message_id != callback.message.message_id:
		return

	await state.set_state(states.InputBetData.waiting_data)

	await messages.edit_bet(
		callback.message,
		"Введите данные ставки в формате: `сума кэф время`\n"
		"Пример: '100 2.5 10:10'",
		pair
	)


@router.message(states.InputBetData.waiting_data)
async def input_data_process(message: types.Message, state: FSMContext):
	if not message.reply_to_message:
		return

	data = await state.get_data()

	pair = data.get("pair")
	bet_id = data.get("bet_id")
	user_id = data.get("user_id")
	callback = data.get("callback")

	if message.from_user.id != user_id or message.reply_to_message.message_id != callback.message.message_id :
		return

	splitted = message.text.split()

	if len(splitted) != 3:
		await callback.answer("Не правильный формат данных")
		return

	sum_amount, coef, time = splitted[0], splitted[1].replace(',', '.'), splitted[2]

	if not sum_amount.isdigit():
		await callback.answer("Неверная сума")
		return

	if '.' not in coef:
		await callback.answer("Неверный кэф")
		return

	if ':' not in time:
		await callback.answer("Неверное время")
		return

	bet = storage.BETS_STORAGE.pop(bet_id)

	if not bet:
		await callback.message.delete()
		await state.clear()
		return

	bet_data = bet["data"]

	await utils.log_bet(bet_data.pair, bet_data.bet, float(sum_amount), float(coef), time, user_id)

	await messages.edit_bet(
		callback.message,
		"Ставка успешно подтверждена\n"
		f"Сума: {sum_amount}\n"
		f"Кэф: {coef}\n"
		f"Время: {time}",
		pair
	)

	await state.clear()


@router.callback_query(F.data.startswith("bet_delete_"))
async def delete_bet(callback: types.CallbackQuery, state: FSMContext):
	current_employee = db.get_employee(callback.from_user.id)
	if current_employee and not current_employee.can_manage_bets:
		return

	bet_id = callback.data.replace("bet_delete_", "")

	bet = storage.BETS_STORAGE.get(bet_id)

	if not bet:
		await callback.message.delete()
		return

	bet_data = bet["data"]

	await state.update_data({
		"pair": bet_data.pair,
		"bet_id": bet_id,
		"user_id": callback.from_user.id,
		"callback": callback
	})

	await state.set_state(states.InputBetData.waiting_delete_reason)

	await messages.edit_bet(
		callback.message,
		"Отправьте видео отчёт на это сообщение",
		bet_data.pair
	)


@router.message(states.InputBetData.waiting_delete_reason, F.video.is_not(None))
async def input_delete_reason(message: types.Message, state: FSMContext):
	if not message.reply_to_message:
		return

	data = await state.get_data()

	pair = data.get("pair")
	bet_id = data.get("bet_id")
	user_id = data.get("user_id")
	callback = data.get("callback")

	if message.from_user.id != user_id or message.reply_to_message.message_id != callback.message.message_id :
		return

	storage.BETS_STORAGE.pop(bet_id)
	employee = db.get_employee(user_id)

	await messages.edit_bet(
		callback.message,
		f"Ставка была удалена by {employee.name}",
		pair
	)

