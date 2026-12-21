import React from 'react'
import './Footer.scss'
import { RiArrowRightSLine } from 'react-icons/ri'
import { useTranslation } from 'react-i18next'
import { showPromoOrAd } from '../../../shared/promo'

export const Footer: React.FC = () => {
  const { t, i18n } = useTranslation()

  return (
    <>
      <div
        key={i18n.language}
        className="site-ad landing-ad"
        data-label={t('advertisement')}
        ref={(el) => showPromoOrAd(el, 'landing-footer', i18n.language)}
      />
      <div className="footer-see-more-link container">
        <a
          className="link"
          href="https://github.com/ArtalkJS/Artalk"
          target="_blank"
          rel="noreferrer"
        >
          <span className="text">{t('see_more_on_github')}</span>
          <span className="icon">
            <RiArrowRightSLine />
          </span>
        </a>

        <span className="star-proposal">
          {t('star_proposal_line_1')}
          <br />
          {t('star_proposal_line_2')}
        </span>
      </div>

      <div className="app-grey-bg app-footer-wrap">
        <div className="app-footer container">
          <div className="brand">Artalk</div>
          <div className="copyright">
            The Artalk. Made with <span className="red">♥️</span>.
          </div>
        </div>
      </div>
    </>
  )
}
