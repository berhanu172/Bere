document.getElementById('regForm').addEventListener('submit', function (e) {
  e.preventDefault();
  let valid = true;

  const fields = {
    fullName: { value: document.getElementById('fullName').value.trim(), errorEl: 'fullNameError' },
    dob: { value: document.getElementById('dob').value, errorEl: 'dobError' },
    parish: { value: document.getElementById('parish').value.trim(), errorEl: 'parishError' },
    phone: { value: document.getElementById('phone').value.trim(), errorEl: 'phoneError' },
  };

  Object.values(fields).forEach(f => document.getElementById(f.errorEl).textContent = '');

  if (!fields.fullName.value) {
    document.getElementById('fullNameError').textContent = 'ስም ያስፈልጋል / Name is required';
    valid = false;
  }

  if (!fields.dob.value) {
    document.getElementById('dobError').textContent = 'የልደት ቀን ያስፈልጋል / DOB is required';
    valid = false;
  }

  if (!fields.parish.value) {
    document.getElementById('parishError').textContent = 'ደብር ያስፈልጋል / Parish is required';
    valid = false;
  }

  const phoneRegex = /^(09|07)\d{8}$/;
  if (!phoneRegex.test(fields.phone.value)) {
    document.getElementById('phoneError').textContent = 'ትክክለኛ ስልክ ቁጥር ያስገቡ / Enter valid phone (09xxxxxxxx)';
    valid = false;
  }

  if (!valid) return;

  const formData = {
    fullName: fields.fullName.value,
    baptismalName: document.getElementById('baptismalName').value.trim(),
    dob: fields.dob.value,
    parish: fields.parish.value,
    phone: fields.phone.value,
    email: document.getElementById('email').value.trim(),
    gender: document.getElementById('gender').value,
  };

  fetch('http://localhost:8080/api/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(formData),
  })
    .then(async res => {
      const data = await res.json();
      if (!res.ok) {
        const errs = data.errors || {};
        Object.keys(errs).forEach(k => {
          const el = document.getElementById(k + 'Error');
          if (el) el.textContent = errs[k];
        });
        return;
      }
      document.getElementById('successMsg').hidden = false;
      document.getElementById('regForm').reset();
    })
    .catch(() => alert('Server unreachable / አገልጋዩ አልተገኘም'));
});
