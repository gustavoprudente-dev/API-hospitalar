/* ==========================================================================
   forms.js — comportamento compartilhado pelos formulários.
   Substitui os quatro blocos <script> que estavam duplicados nas páginas.

   A validação aqui é conveniência: ela evita uma ida ao servidor para erros
   óbvios, mas não é garantia de nada. Quem envia a requisição fora do
   navegador ignora todo este arquivo — por isso o servidor revalida tudo.
   ========================================================================== */

(function () {
    'use strict';

    /* ------------------------------------------------------------- alertas */

    var ICONES_ALERTA = {
        success: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path><polyline points="22 4 12 14.01 9 11.01"></polyline></svg>',
        error: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"></circle><line x1="15" y1="9" x2="9" y2="15"></line><line x1="9" y1="9" x2="15" y2="15"></line></svg>'
    };

    function mostrarAlerta() {
        var params = new URLSearchParams(window.location.search);
        var status = params.get('status');
        var msg = params.get('msg');

        if (!status || !msg) {
            return;
        }

        var caixa = document.getElementById('alert-box');
        var texto = document.getElementById('alert-message');
        if (!caixa || !texto) {
            return;
        }

        var chave = status === 'success' ? 'success' : 'error';

        // URLSearchParams.get() já devolve o valor decodificado. Decodificar de
        // novo quebraria qualquer mensagem contendo '%'.
        texto.textContent = msg;
        if (!caixa.querySelector('svg')) {
            texto.insertAdjacentHTML('beforebegin', ICONES_ALERTA[chave]);
        }
        caixa.classList.remove('hidden');
        caixa.classList.add(chave);

        // Limpa a query da barra de endereço para que um F5 não repita o banner
        // de uma operação que já terminou.
        if (window.history.replaceState) {
            window.history.replaceState({}, '', window.location.pathname);
        }
    }

    /* -------------------------------------------------------------- máscaras */

    function apenasDigitos(valor, maximo) {
        return valor.replace(/\D/g, '').slice(0, maximo);
    }

    function formatarCPF(valor) {
        var d = apenasDigitos(valor, 11);
        if (d.length > 9) {
            return d.slice(0, 3) + '.' + d.slice(3, 6) + '.' + d.slice(6, 9) + '-' + d.slice(9);
        }
        if (d.length > 6) {
            return d.slice(0, 3) + '.' + d.slice(3, 6) + '.' + d.slice(6);
        }
        if (d.length > 3) {
            return d.slice(0, 3) + '.' + d.slice(3);
        }
        return d;
    }

    function formatarTelefone(valor) {
        var d = apenasDigitos(valor, 11);
        if (d.length > 10) {
            return '(' + d.slice(0, 2) + ') ' + d.slice(2, 7) + '-' + d.slice(7);
        }
        if (d.length > 6) {
            return '(' + d.slice(0, 2) + ') ' + d.slice(2, 6) + '-' + d.slice(6);
        }
        if (d.length > 2) {
            return '(' + d.slice(0, 2) + ') ' + d.slice(2);
        }
        return d;
    }

    function aplicarMascara(campo, formatador) {
        campo.addEventListener('input', function () {
            // A digitação é quase sempre no fim do campo, então reescrever o
            // valor inteiro não atrapalha o cursor no uso normal.
            campo.value = formatador(campo.value);
        });
    }

    /* ------------------------------------------------------------ validação */

    // As mensagens repetem as do servidor para que o usuário veja sempre o
    // mesmo texto, tenha o erro sido pego aqui ou no back-end.
    function erroDoCampo(campo) {
        var valor = campo.value.trim();

        if (campo.hasAttribute('required') && valor === '') {
            return campo.dataset.rotulo
                ? 'Informe ' + campo.dataset.rotulo + '.'
                : 'Campo obrigatório.';
        }

        if (valor === '') {
            return null;
        }

        if (campo.dataset.validar === 'cpf' && apenasDigitos(valor, 11).length !== 11) {
            return 'CPF inválido: informe exatamente 11 dígitos.';
        }

        if (campo.dataset.validar === 'nascimento') {
            var data = new Date(valor + 'T00:00:00');
            if (isNaN(data.getTime())) {
                return 'Data de nascimento inválida: use o formato AAAA-MM-DD.';
            }
            if (data > new Date()) {
                return 'Data de nascimento não pode estar no futuro.';
            }
            if (data.getFullYear() < 1900) {
                return 'Data de nascimento anterior a 1900 não é aceita.';
            }
        }

        return null;
    }

    function marcarCampo(campo) {
        var grupo = campo.closest('.form-group');
        if (!grupo) {
            return true;
        }

        var erro = erroDoCampo(campo);
        var alvo = grupo.querySelector('.field-error');

        if (erro) {
            grupo.classList.add('invalid');
            if (alvo) {
                alvo.textContent = erro;
            }
            return false;
        }

        grupo.classList.remove('invalid');
        return true;
    }

    /* ------------------------------------------------------------ inicialização */

    function iniciar() {
        mostrarAlerta();

        document.querySelectorAll('[data-validar="cpf"]').forEach(function (campo) {
            aplicarMascara(campo, formatarCPF);
        });

        document.querySelectorAll('[data-mascara="telefone"]').forEach(function (campo) {
            aplicarMascara(campo, formatarTelefone);
        });

        var campos = document.querySelectorAll('.form-group input, .form-group textarea');

        campos.forEach(function (campo) {
            // Só valida ao sair do campo; avisar durante a digitação acusaria
            // erro antes de a pessoa terminar de preencher.
            campo.addEventListener('blur', function () {
                marcarCampo(campo);
            });
            // Uma vez marcado como inválido, o campo se corrige em tempo real.
            campo.addEventListener('input', function () {
                var grupo = campo.closest('.form-group');
                if (grupo && grupo.classList.contains('invalid')) {
                    marcarCampo(campo);
                }
            });
        });

        var form = document.querySelector('form');
        if (!form) {
            return;
        }

        form.addEventListener('submit', function (evento) {
            // O formulário de exclusão tem um confirm() no atributo onsubmit,
            // que roda antes deste listener. Se o usuário cancelou, não há o
            // que validar.
            if (evento.defaultPrevented) {
                return;
            }

            var primeiroInvalido = null;

            campos.forEach(function (campo) {
                if (!marcarCampo(campo) && !primeiroInvalido) {
                    primeiroInvalido = campo;
                }
            });

            if (primeiroInvalido) {
                evento.preventDefault();
                primeiroInvalido.focus();
            }
        });
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', iniciar);
    } else {
        iniciar();
    }
})();
