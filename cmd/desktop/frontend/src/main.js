import './style.css';
import { GenerateArgon2id } from '../wailsjs/go/main/App';

window.togglePasswordVisibility = function(inputId, btn) {
    const input = document.getElementById(inputId);
    const eyeIcon = btn.querySelector('.eye-icon');
    const eyeOffIcon = btn.querySelector('.eye-off-icon');

    if (input.type === 'password') {
        input.type = 'text';
        eyeIcon.style.display = 'none';
        eyeOffIcon.style.display = 'block';
    } else {
        input.type = 'password';
        eyeIcon.style.display = 'block';
        eyeOffIcon.style.display = 'none';
    }
};

window.switchTab = function(tabId) {
    document.querySelectorAll('.tab-btn').forEach(btn => btn.classList.remove('active'));
    document.querySelectorAll('.tab-content').forEach(content => content.classList.remove('active'));
    
    document.querySelector(`.tab-btn[onclick="switchTab('${tabId}')"]`).classList.add('active');
    document.getElementById(`tab-${tabId}`).classList.add('active');
};

window.copyHash = function(btn) {
    var copyText = document.getElementById("hash_result");
    copyText.select();
    copyText.setSelectionRange(0, 99999);
    
    navigator.clipboard.writeText(copyText.value).then(function() {
        var originalText = btn.innerText;
        btn.innerText = "Đã copy!";
        setTimeout(function() {
            btn.innerText = originalText;
        }, 2000);
    }).catch(function(err) {
        console.error('Lỗi khi copy: ', err);
    });
};

document.getElementById('argon-form').addEventListener('submit', function(e) {
    e.preventDefault();
    
    const hint = document.getElementById('hint').value;
    const deterministic = document.getElementById('deterministic').checked;
    const pepper = document.getElementById('master_key').value;
    
    const timeCost = parseInt(document.getElementById('timeCost').value) || 2;
    const memoryCost = parseInt(document.getElementById('memoryCostMB').value) || 64;
    const threads = parseInt(document.getElementById('threads').value) || 2;
    const keyLength = parseInt(document.getElementById('keyLength').value) || 16;
    const saltLength = parseInt(document.getElementById('saltLength').value) || 16;

    const params = {
        timeCost: timeCost,
        memoryCost: memoryCost,
        threads: threads,
        keyLength: keyLength,
        saltLength: saltLength
    };

    GenerateArgon2id(hint, deterministic, pepper, params)
        .then(result => {
            const errAlert = document.getElementById('error-alert');
            const resultSection = document.getElementById('result-section');
            
            if (result.error) {
                errAlert.textContent = result.error;
                errAlert.style.display = 'block';
                resultSection.style.display = 'none';
            } else {
                errAlert.style.display = 'none';
                resultSection.style.display = 'block';
                document.getElementById('hash_result').value = result.hash;
                document.getElementById('hash_len').textContent = `(${result.hash.length} ký tự)`;
                document.getElementById('full_encoded').textContent = result.encoded;
            }
        })
        .catch(err => {
            console.error(err);
            const errAlert = document.getElementById('error-alert');
            errAlert.textContent = "Lỗi khi gọi API.";
            errAlert.style.display = 'block';
        });
});

window.generateRandomPassword = function() {
    const length = parseInt(document.getElementById('rand-length').value) || 16;
    const incUpper = document.getElementById('inc-uppercase').checked;
    const incLower = document.getElementById('inc-lowercase').checked;
    const incNum = document.getElementById('inc-numbers').checked;
    const incSym = document.getElementById('inc-symbols').checked;
    const minNum = parseInt(document.getElementById('min-numbers').value) || 0;
    const minSym = parseInt(document.getElementById('min-special').value) || 0;
    const avoidAmb = document.getElementById('avoid-ambiguous').checked;

    let upperChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
    let lowerChars = "abcdefghijklmnopqrstuvwxyz";
    let numChars = "0123456789";
    let symChars = "!@#$%^&*";

    if (avoidAmb) {
        upperChars = upperChars.replace(/[IO]/g, ""); 
        lowerChars = lowerChars.replace(/[ilo]/g, ""); 
        numChars = numChars.replace(/[01]/g, ""); 
    }

    let allChars = "";
    if (incUpper) allChars += upperChars;
    if (incLower) allChars += lowerChars;
    if (incNum) allChars += numChars;
    if (incSym) allChars += symChars;

    if (allChars.length === 0) {
        document.getElementById('rand-pwd-result').textContent = "Chọn ít nhất 1 loại ký tự";
        return;
    }

    let password = "";
    let requiredChars = [];

    if (incNum) {
        for(let i=0; i<minNum; i++) {
            if(numChars.length > 0) requiredChars.push(numChars[Math.floor(Math.random() * numChars.length)]);
        }
    }
    if (incSym) {
        for(let i=0; i<minSym; i++) {
            if(symChars.length > 0) requiredChars.push(symChars[Math.floor(Math.random() * symChars.length)]);
        }
    }

    let remainingLength = Math.max(0, length - requiredChars.length);
    for (let i = 0; i < remainingLength; i++) {
        password += allChars[Math.floor(Math.random() * allChars.length)];
    }

    password = password + requiredChars.join('');
    
    let arr = password.split('');
    for (let i = arr.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [arr[i], arr[j]] = [arr[j], arr[i]];
    }
    password = arr.join('');
    password = password.slice(0, length);

    document.getElementById('rand-pwd-result').textContent = password;
};

window.copyRandomPassword = function() {
    const pwd = document.getElementById('rand-pwd-result').textContent;
    if (!pwd || pwd === "Chọn ít nhất 1 loại ký tự") return;
    
    const btn = document.getElementById('rand-copy-btn');
    const originalHTML = btn.innerHTML;
    
    navigator.clipboard.writeText(pwd).then(() => {
      btn.innerHTML = '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="green" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>';
      setTimeout(() => { btn.innerHTML = originalHTML; }, 2000);
    }).catch((err) => {
      console.error('Lỗi khi copy: ', err);
    });
};

window.addEventListener('DOMContentLoaded', () => {
    generateRandomPassword();
});
