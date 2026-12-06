import '../css/style.css';
import $ from 'jquery';

window.$ = window.jQuery = $;

// Menampilkan notifikasi singkat di pojok kanan bawah
function showToast(message, isError = false) {
  const $box = $('#toast-box');
  $box
    .removeClass('hidden border-red-300 text-red-700 bg-red-50 border-emerald-300 text-emerald-700 bg-emerald-50')
    .addClass(
      isError
        ? 'border-red-300 text-red-700 bg-red-50'
        : 'border-emerald-300 text-emerald-700 bg-emerald-50'
    )
    .text(message);

  clearTimeout(window._toastTimer);
  window._toastTimer = setTimeout(() => {
    $box.addClass('hidden');
  }, 3000);
}

function formatRp(num) {
  return 'Rp ' + Number(num || 0).toLocaleString('id-ID');
}

function escapeHtml(str) {
  return String(str || '').replace(/[&<>"']/g, (ch) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
  }[ch]));
}

// Helper pindah tab untuk halaman Pegawai dan Admin
function setupTabs(btnSelector, panelSelector) {
  $(btnSelector).on('click', function () {
    const target = $(this).data('target');
    $(btnSelector).removeClass('bg-blue-50 text-blue-700').addClass('text-gray-700 hover:bg-gray-100');
    $(this).addClass('bg-blue-50 text-blue-700').removeClass('text-gray-700 hover:bg-gray-100');

    $(panelSelector).addClass('hidden');
    $(target).removeClass('hidden');
  });
}

function loadBookDetail(productId) {
  $.get('/api/product', { id: productId })
    .done((res) => {
      const p = res.product;
      $('#modal-book-title').text(p.name);
      $('#modal-book-author').text(p.author || '-');
      $('#modal-book-price').text(formatRp(p.price));
      $('#modal-book-stock').text('Stok: ' + p.stock);
      $('#modal-book-desc').text(p.description || 'Belum ada deskripsi.');
      $('#review-product-id').val(p.id);

      const $reviews = $('#modal-reviews').empty();
      const list = res.reviews || [];
      if (list.length === 0) {
        $reviews.append('<p class="text-xs text-gray-500">Belum ada ulasan untuk buku ini.</p>');
      } else {
        list.forEach((r) => {
          $reviews.append(
            `<div class="p-2 bg-gray-50 border border-gray-200 rounded">
              <div class="flex justify-between text-xs font-semibold text-gray-800">
                <span>${escapeHtml(r.username)}</span>
                <span>Rating ${r.rating}/5</span>
              </div>
              <p class="text-xs text-gray-600 mt-1">${escapeHtml(r.comment)}</p>
            </div>`
          );
        });
      }

      $('#detail-modal').removeClass('hidden');
    })
    .fail(() => showToast('Gagal memuat detail buku', true));
}

$(document).ready(() => {
  // --- 1. KATALOG BUKU ---
  function filterBooksClient() {
    if ($('#book-grid').length === 0) return;
    const keyword = ($('#search-book').val() || '').toLowerCase().trim();
    const genre = ($('#filter-genre').val() || '').toLowerCase().trim();

    $('.book-card').each(function () {
      const $card = $(this);
      const title = String($card.data('title') || '').toLowerCase();
      const author = String($card.data('author') || '').toLowerCase();
      const genres = String($card.data('genres') || '').toLowerCase();

      const matchText = !keyword || title.includes(keyword) || author.includes(keyword);
      const matchGenre = !genre || genres.split(',').includes(genre);
      $card.toggleClass('hidden', !(matchText && matchGenre));
    });
  }

  $('#search-book').on('keyup', filterBooksClient);
  $('#filter-genre').on('change', filterBooksClient);

  $('.btn-detail').on('click', function () {
    loadBookDetail($(this).data('id'));
  });

  $('#close-detail-modal').on('click', () => {
    $('#detail-modal').addClass('hidden');
  });

  $('#detail-modal').on('click', function (e) {
    if (e.target === this) {
      $(this).addClass('hidden');
    }
  });

  $('#form-add-review').on('submit', function (e) {
    e.preventDefault();
    const productId = $('#review-product-id').val();
    $.post('/api/review/add', $(this).serialize())
      .done((res) => {
        showToast(res.message);
        $(this).find('input[name="comment"]').val('');
        loadBookDetail(productId);
      })
      .fail((xhr) => {
        showToast(xhr.responseJSON?.error || 'Gagal mengirim ulasan', true);
      });
  });

  $('.btn-add-cart').on('click', function () {
    const productId = $(this).data('id');
    $.post('/api/cart/add', { product_id: productId, qty: 1 })
      .done((res) => {
        $('#nav-cart-count').text(res.cart_count);
        showToast(res.message);
      })
      .fail((xhr) => {
        if (xhr.status === 401) {
          window.location.href = '/login';
          return;
        }
        showToast(xhr.responseJSON?.error || 'Gagal menambah ke keranjang', true);
      });
  });

  // --- 2. LOGIN & REGISTER ---
  function switchAuthTab(mode) {
    const isReg = mode === 'register';
    $('#form-login').toggleClass('hidden', isReg);
    $('#form-register').toggleClass('hidden', !isReg);
    $('#tab-login')
      .toggleClass('border-b-2 border-blue-600 text-blue-600', !isReg)
      .toggleClass('text-gray-500', isReg);
    $('#tab-register')
      .toggleClass('border-b-2 border-blue-600 text-blue-600', isReg)
      .toggleClass('text-gray-500', !isReg);
  }

  $('#tab-login').on('click', () => switchAuthTab('login'));
  $('#tab-register').on('click', () => switchAuthTab('register'));

  $('.btn-demo-fill').on('click', function () {
    switchAuthTab('login');
    $('#login-username').val($(this).data('user'));
    $('#login-password').val($(this).data('pass'));
  });

  // --- 3. KERANJANG & CHECKOUT ---
  function updateCartItem(productId, nextQty) {
    $.post('/api/cart/update', { product_id: productId, qty: nextQty })
      .done(() => window.location.reload())
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Gagal memperbarui keranjang', true));
  }

  $('.btn-qty').on('click', function () {
    const productId = $(this).data('id');
    const delta = Number($(this).data('delta'));
    const current = Number($(this).closest('tr').find('.item-qty').text());
    updateCartItem(productId, current + delta);
  });

  $('.btn-remove-cart').on('click', function () {
    updateCartItem($(this).data('id'), 0);
  });

  function submitCheckout(mode) {
    const payment = $('#checkout-payment').val();
    $.post('/api/checkout', { payment, mode })
      .done((res) => {
        showToast(res.message);
        setTimeout(() => {
          window.location.href = '/orders';
        }, 500);
      })
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Checkout gagal', true));
  }

  $('#btn-checkout-buy').on('click', () => submitCheckout('buy'));
  $('#btn-checkout-preorder').on('click', () => submitCheckout('preorder'));

  // --- 4. ULASAN DARI HALAMAN PESANAN ---
  $('.btn-review-order').on('click', function () {
    $('#review-order-id').val($(this).data('order-id'));
    $('#review-product-name').text($(this).data('product-name'));
    $('#form-order-review').find('textarea[name="comment"]').val('');
    $('#review-modal').removeClass('hidden');
  });

  $('#close-review-modal').on('click', () => $('#review-modal').addClass('hidden'));

  $('#review-modal').on('click', function (e) {
    if (e.target === this) {
      $(this).addClass('hidden');
    }
  });

  $('#form-order-review').on('submit', function (e) {
    e.preventDefault();
    $.post('/api/orders/review', $(this).serialize())
      .done((res) => {
        showToast(res.message);
        setTimeout(() => window.location.reload(), 400);
      })
      .fail((xhr) => {
        showToast(xhr.responseJSON?.error || 'Gagal mengirim ulasan', true);
      });
  });

  // --- 5. PANEL PEGAWAI / STAFF ---
  setupTabs('.staff-nav-btn', '.staff-tab');

  $('.btn-filter-order').on('click', function () {
    const status = $(this).data('status');
    $('.btn-filter-order').removeClass('bg-gray-800 text-white').addClass('bg-white text-gray-700');
    $(this).addClass('bg-gray-800 text-white').removeClass('bg-white text-gray-700');

    $('.staff-order-row').each(function () {
      const rowStatus = $(this).data('status');
      $(this).toggleClass('hidden', status !== 'all' && rowStatus !== status);
    });
  });

  $('.btn-order-decide').on('click', function () {
    const orderId = $(this).data('id');
    const action = $(this).data('action');
    $.post('/api/staff/order', { order_id: orderId, action })
      .done((res) => {
        showToast(res.message);
        setTimeout(() => window.location.reload(), 400);
      })
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Gagal memproses pesanan', true));
  });

  $('.btn-add-stock').on('click', function () {
    const productId = $(this).data('id');
    const $row = $(this).closest('tr');
    const delta = $row.find('.input-add-stock').val();

    $.post('/api/staff/stock', { product_id: productId, delta })
      .done((res) => {
        $row.find('.stock-value').text(res.new_stock).removeClass('text-red-600').addClass('text-gray-900');
        showToast(res.message);
      })
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Gagal menambah stok', true));
  });

  $('#form-add-book').on('submit', function (e) {
    e.preventDefault();
    $.post('/api/staff/product/add', $(this).serialize())
      .done((res) => {
        showToast(res.message);
        setTimeout(() => window.location.reload(), 400);
      })
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Gagal menambah buku', true));
  });

  // --- 6. DASHBOARD KHUSUS ADMIN ---
  setupTabs('.admin-nav-btn', '.admin-tab');

  $('#form-admin-user').on('submit', function (e) {
    e.preventDefault();
    $.post('/api/admin/user/create', $(this).serialize())
      .done((res) => {
        showToast(res.message);
        setTimeout(() => window.location.reload(), 400);
      })
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Gagal membuat akun', true));
  });

  $('.select-user-role').on('change', function () {
    const userId = $(this).data('user-id');
    const role = $(this).val();
    $.post('/api/admin/user/role', { user_id: userId, role })
      .done((res) => showToast(res.message))
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Gagal mengubah role', true));
  });

  $('#form-admin-genre').on('submit', function (e) {
    e.preventDefault();
    $.post('/api/admin/genre', $(this).serialize())
      .done((res) => {
        showToast(res.message);
        setTimeout(() => window.location.reload(), 400);
      })
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Gagal menambah genre', true));
  });

  $('.btn-delete-genre').on('click', function () {
    const id = $(this).data('id');
    $.post('/api/admin/genre', { action: 'delete', id })
      .done((res) => {
        showToast(res.message);
        setTimeout(() => window.location.reload(), 300);
      })
      .fail((xhr) => showToast(xhr.responseJSON?.error || 'Gagal menghapus genre', true));
  });
});
