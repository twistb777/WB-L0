document.addEventListener('DOMContentLoaded', () => {
  const form = document.querySelector('#orderForm')
  const input = document.querySelector('#orderId')
  const output = document.querySelector('#output')

  form.addEventListener('submit', async (e) => {
    e.preventDefault()
    const id = input.value.trim()
    if (!id) return showMessage('Введите номер заказа.')

    try {
      const res = await fetch(`/order/${id}`)
      if (!res.ok) {
        if (res.status === 404)
          showMessage(`Заказ с номером "${id}" не найден.`)
        else showMessage('Ошибка при обращении к серверу.')
        return
      }
      const data = await res.json()
      renderOrder(data)
    } catch {
      showMessage('Нет соединения с сервером.')
    }
  })

  function showMessage(text) {
    output.innerHTML = `<div class="alert">${text}</div>`
  }

  function renderOrder(o) {
    const renderItems = (arr) => {
      if (!arr?.length) return ''
      return `
                <div class="items">
                    <h3>Список товаров</h3>
                    <table>
                        <thead>
                            <tr><th>ID</th><th>Название</th><th>Бренд</th><th>Цена</th><th>Сумма</th></tr>
                        </thead>
                        <tbody>
                            ${arr
                              .map(
                                (i) => `
                                <tr>
                                    <td>${i.chrt_id}</td>
                                    <td>${i.name}</td>
                                    <td>${i.brand}</td>
                                    <td>${i.price}</td>
                                    <td>${i.total_price}</td>
                                </tr>
                            `
                              )
                              .join('')}
                        </tbody>
                    </table>
                </div>
            `
    }

    output.innerHTML = `
            <div class="details">
                <h2>Заказ ${o.order_uid}</h2>
                <table>
                    <tr><th>Трек</th><td>${o.track_number}</td></tr>
                    <tr><th>Создан</th><td>${new Date(
                      o.date_created
                    ).toLocaleString()}</td></tr>
                </table>
                <h3>Доставка</h3>
                <table>
                    <tr><th>Получатель</th><td>${o.delivery.name}</td></tr>
                    <tr><th>Телефон</th><td>${o.delivery.phone}</td></tr>
                    <tr><th>Адрес</th><td>${o.delivery.city}, ${
      o.delivery.address
    }</td></tr>
                </table>
                <h3>Оплата</h3>
                <table>
                    <tr><th>Транзакция</th><td>${
                      o.payment.transaction
                    }</td></tr>
                    <tr><th>Сумма</th><td>${o.payment.amount} ${
      o.payment.currency
    }</td></tr>
                    <tr><th>Банк</th><td>${o.payment.bank}</td></tr>
                </table>
                ${renderItems(o.items)}
            </div>
        `
  }
})
