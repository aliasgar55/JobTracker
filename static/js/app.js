document.addEventListener("DOMContentLoaded", function () {
    console.log("LinkedIn Jobs app loaded");

    // Initialize Bootstrap tooltips
    document.querySelectorAll('[data-bs-toggle="tooltip"]').forEach(el => {
        new bootstrap.Tooltip(el);
    });

    document.addEventListener('keydown', function(e) {
        const modal = document.getElementById('jdModal');
        if (!modal || !modal.classList.contains('show')) return;
        if (e.key === 'ArrowLeft') navigateJD(-1);
        if (e.key === 'ArrowRight') navigateJD(1);
    });

    // Open modal if hash is present
    const hash = window.location.hash;
    if (hash && hash.startsWith('#job-')) {
        const id = parseInt(hash.replace('#job-', ''));
        if (id) viewJD(id);
    }

    // Close modal on browser back
    window.addEventListener('popstate', function() {
        const modal = document.getElementById('jdModal');
        if (modal && modal.classList.contains('show')) {
            bootstrap.Modal.getInstance(modal).hide();
        }
        // Re-open if navigated to a hash
        const h = window.location.hash;
        if (h && h.startsWith('#job-')) {
            const id = parseInt(h.replace('#job-', ''));
            if (id) viewJD(id);
        }
    });

    // Remove hash when modal closes (only if not from popstate)
    const jdModal = document.getElementById('jdModal');
    if (jdModal) {
        jdModal.addEventListener('hidden.bs.modal', function() {
            if (window.location.hash.startsWith('#job-')) {
                history.pushState(null, '', window.location.pathname + window.location.search);
            }
        });
    }
});

let currentPrevId = 0;
let currentNextId = 0;
let currentJobId = 0;
let currentLinkedInJobId = '';

function timeAgo(date) {
    const now = new Date();
    const diff = now - date;
    const minutes = Math.floor(diff / 60000);
    const hours = Math.floor(diff / 3600000);
    const days = Math.floor(diff / 86400000);
    const weeks = Math.floor(days / 7);

    if (minutes < 1) return 'just now';
    if (minutes < 60) return `${minutes} minutes ago`;
    if (hours < 24) return `${hours} hours ago`;
    if (days < 7) return `${days} days ago`;
    if (days < 30) return `${weeks} weeks ago`;
    return date.toLocaleDateString();
}

function fetchJD(id, jobId, btn) {
    btn.disabled = true;
    btn.innerHTML = '<i class="bi bi-hourglass-split me-1"></i>Fetching...';

    fetch(`/api/v1/internal/scrap/${jobId}/detail`, { method: 'POST' })
        .then(res => res.json())
        .then(data => {
            btn.outerHTML = `<button class="btn btn-sm btn-outline-success" onclick="viewJD(${id})"><i class="bi bi-file-text me-1"></i>View JD</button>`;
        })
        .catch(err => {
            btn.disabled = false;
            btn.innerHTML = '<i class="bi bi-exclamation-triangle me-1"></i>Failed';
            btn.classList.replace('btn-outline-primary', 'btn-outline-danger');
        });
}

function viewJD(id) {
    loadJD(id);
}

function navigateJD(direction) {
    const id = direction === -1 ? currentPrevId : currentNextId;
    if (!id) return;
    loadJD(id);
}

function loadJD(id) {
    currentJobId = id;
    history.pushState(null, '', window.location.pathname + window.location.search + `#job-${id}`);
    updateStage('viewed');
    document.getElementById('jd-modal-loading').classList.remove('d-none');
    document.getElementById('jd-modal-content').classList.add('d-none');
    document.getElementById('jd-applied-confirm').classList.add('d-none');
    document.getElementById('jd-portal-select-wrap').classList.add('d-none');
    document.getElementById('jd-modal-apply').classList.remove('d-none');
    document.getElementById('jd-portal-select').value = '';
    document.getElementById('jd-prev-btn').disabled = true;
    document.getElementById('jd-next-btn').disabled = true;

    const modal = document.getElementById('jdModal');
    if (!modal.classList.contains('show')) {
        new bootstrap.Modal(modal).show();
    }

    // Get current page filters
    const params = new URLSearchParams(window.location.search);
    const sort = params.get('sort') || 'recent';
    const q = params.get('q') || '';
    const posted = params.get('posted') || '';
    const location = params.get('location') || '';
    const company = params.get('company') || '';

    // Fetch job detail
    fetch(`/api/v1/internal/jobs/${id}`)
        .then(res => res.json())
        .then(job => {
            document.getElementById('jd-modal-title').textContent = job.position;
            currentLinkedInJobId = job.job_id;
            document.getElementById('jd-modal-subtitle').textContent = `${job.company} · ${job.location}`;
            document.getElementById('jd-modal-apply').href = job.job_url;

            // Pre-populate portal from company
            if (job.company_ref && job.company_ref.portal) {
                document.getElementById('jd-portal-select').value = job.company_ref.portal;
            }

            // Job info section (like the card)
            let info = '<div class="d-flex align-items-center gap-3 mb-3">';
            if (job.company_logo) {
                info += `<img src="${job.company_logo}" alt="${job.company}" class="rounded" style="width: 48px; height: 48px; object-fit: contain;">`;
            } else {
                info += `<div class="bg-light rounded d-flex align-items-center justify-content-center" style="width: 48px; height: 48px;"><i class="bi bi-building text-muted"></i></div>`;
            }
            info += `<div>`;
            info += `<h5 class="fw-bold text-primary mb-0">${job.position} <small class="text-muted fw-normal ms-2">#${job.job_id}</small></h5>`;
            info += `<p class="fw-semibold mb-0">${job.company_url ? `<a href="${job.company_url}" target="_blank" class="text-decoration-none text-body">${job.company} <i class="bi bi-box-arrow-up-right small text-muted"></i></a>` : job.company}</p>`;
            info += `<p class="text-muted small mb-0"><i class="bi bi-geo-alt me-1"></i>${job.location}</p>`;
            info += `</div></div>`;

            // Badges
            let badges = '<div class="d-flex flex-wrap gap-2 mb-3">';
            // Stage chip
            if (job.stats && job.stats.stage) {
                const stageColors = {applied: 'bg-success text-white', draft: 'bg-warning text-dark', viewed: 'bg-primary text-white', offer: 'bg-purple text-white', rejected: 'bg-danger text-white'};
                const cls = stageColors[job.stats.stage] || 'border border-secondary text-body-secondary';
                badges += `<span class="badge ${cls}">${job.stats.stage}</span>`;
            } else {
                badges += `<span class="badge border border-secondary text-body-secondary">new</span>`;
            }
            if (job.salary) badges += `<span class="badge bg-success-subtle text-success"><i class="bi bi-cash me-1"></i>${job.salary}</span>`;
            if (job.salary_range) badges += `<span class="badge bg-success-subtle text-success"><i class="bi bi-cash me-1"></i>${job.salary_range}</span>`;
            if (job.benefit_text) badges += `<span class="badge bg-info-subtle text-info"><i class="bi bi-star me-1"></i>${job.benefit_text}</span>`;
            if (job.seniority_level) badges += `<span class="badge bg-primary-subtle text-primary">${job.seniority_level}</span>`;
            if (job.employment_type) badges += `<span class="badge bg-info-subtle text-info">${job.employment_type}</span>`;
            if (job.applicants) badges += `<span class="badge bg-warning-subtle text-warning"><i class="bi bi-people me-1"></i>${job.applicants}</span>`;
            if (job.industries) badges += `<span class="badge bg-secondary-subtle text-secondary">${job.industries}</span>`;
            if (job.is_closed) badges += `<span class="badge bg-danger">Closed</span>`;
            if (job.ago_time && job.ago_time !== '0001-01-01T00:00:00Z') {
                const posted = new Date(job.ago_time);
                badges += `<span class="badge bg-secondary-subtle text-secondary"><i class="bi bi-clock me-1"></i>${posted.toLocaleDateString()} ${posted.toLocaleTimeString([], {hour: '2-digit', minute: '2-digit'})}</span>`;
            }
            badges += '</div>';

            // Meta info
            let meta = '<div class="small text-muted mb-3 pb-3 border-bottom">';
            if (job.ago_time && job.ago_time !== '0001-01-01T00:00:00Z') {
                meta += `<span>Posted: ${timeAgo(new Date(job.ago_time))}</span>`;
            }
            if (job.CreatedAt) {
                meta += `<span class="ms-3">Added: ${new Date(job.CreatedAt).toLocaleString()}</span>`;
            }
            if (job.scraper_ref && job.scraper_ref.title) {
                meta += `<span class="ms-3">Scraper: ${job.scraper_ref.title}</span>`;
            }
            meta += '</div>';

            let jdHtml = job.raw_html || '<p class="text-muted">Fetching job description...</p>';
            jdHtml = jdHtml.replace(/(\d+\.?\d*\s*\+?\s*(?:[-–—]\s*\d+\.?\d*|\s*to\s*\d+\.?\d*)?\s*(?:years?|yrs?))/gi, '<mark>$1</mark>');
            document.getElementById('jd-modal-content').innerHTML = info + badges + meta + '<div class="job-description">' + jdHtml + '</div>';
            document.getElementById('jd-modal-loading').classList.add('d-none');
            document.getElementById('jd-modal-content').classList.remove('d-none');
            document.getElementById('jd-modal-body').scrollTop = 0;

            // If JD not fetched yet, trigger fetch and reload
            if (!job.is_details_fetched) {
                fetch(`/api/v1/internal/scrap/${job.job_id}/detail`, { method: 'POST' })
                    .then(res => {
                        if (res.ok) {
                            loadJD(id);
                        } else {
                            document.querySelector('.job-description').innerHTML = '<div class="alert alert-danger">Failed to fetch job description.</div>';
                        }
                    })
                    .catch(() => {
                        document.querySelector('.job-description').innerHTML = '<div class="alert alert-danger">Failed to fetch job description.</div>';
                    });
            }

            // Check if draft — show "Did you apply?" at bottom
            if (job.stats && job.stats.stage === 'draft') {
                document.getElementById('jd-modal-content').insertAdjacentHTML('beforeend',
                    '<div class="alert alert-warning mt-4 d-flex align-items-center justify-content-between" id="jd-draft-prompt">' +
                    '<span>Did you apply to this job?</span>' +
                    '<div><button class="btn btn-sm btn-success me-2" onclick="confirmApplied(true)">Yes</button>' +
                    '<button class="btn btn-sm btn-outline-secondary" onclick="confirmApplied(false)">No</button></div></div>'
                );
            }
        })
        .catch(err => {
            document.getElementById('jd-modal-loading').innerHTML = '<p class="text-danger">Failed to load job description.</p>';
        });

    // Fetch adjacent IDs
    fetch(`/api/v1/internal/jobs/${id}/adjacent?sort=${sort}&q=${encodeURIComponent(q)}&posted=${posted}&location=${encodeURIComponent(location)}&company=${company}`)
        .then(res => res.json())
        .then(data => {
            currentPrevId = data.prev_id;
            currentNextId = data.next_id;
            document.getElementById('jd-prev-btn').disabled = !data.prev_id;
            document.getElementById('jd-next-btn').disabled = !data.next_id;
        });
}

function updateStage(stage) {
    if (!currentJobId) return;
    fetch(`/api/v1/internal/jobs/${currentJobId}/stage`, {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({stage: stage})
    });
}

function showAppliedConfirm() {
    document.getElementById('jd-applied-confirm').classList.remove('d-none');
    document.getElementById('jd-modal-apply').classList.add('d-none');
    updateStage('draft');
}

function confirmApplied(applied) {
    document.getElementById('jd-applied-confirm').classList.add('d-none');
    document.getElementById('jd-modal-apply').classList.remove('d-none');
    const draftPrompt = document.getElementById('jd-draft-prompt');
    if (draftPrompt) draftPrompt.remove();
    if (applied) {
        updateStage('applied');
        // Show portal selector
        document.getElementById('jd-portal-select-wrap').classList.remove('d-none');
        document.getElementById('jd-modal-apply').classList.add('d-none');
    }
}

function updatePortal(portal) {
    if (!currentJobId || !portal) return;
    fetch(`/api/v1/internal/jobs/${currentJobId}/portal`, {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({portal: portal})
    });
    // Hide dropdown after selection
    document.getElementById('jd-portal-select-wrap').classList.add('d-none');
    document.getElementById('jd-modal-apply').classList.remove('d-none');
}

function refreshJD() {
    if (!currentJobId || !currentLinkedInJobId) return;
    fetch(`/api/v1/internal/scrap/${currentLinkedInJobId}/detail`, { method: 'POST' })
        .then(() => loadJD(currentJobId));
}
