package notify_pusher

import (
	"html"
	"time"

	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/internal/i18n"
	"github.com/artalkjs/artalk/v2/internal/log"
	"github.com/artalkjs/artalk/v2/internal/notify_pusher/sender"
	"github.com/artalkjs/artalk/v2/internal/template"
)

func (pusher *NotifyPusher) multiPush(comment *entity.Comment, pComment *entity.Comment) {
	if !pusher.checkNeedMultiPush(comment, pComment) {
		return
	}

	// 通知消息
	allAdmins := pusher.dao.GetAllAdminIDs()
	if len(allAdmins) == 0 {
		log.Warn("Multi push disabled: no admin user found")
		return
	}

	firstAdminUser := allAdmins[0]
	subject, body := pusher.getAdminNotifySubjectBody(comment, firstAdminUser)

	log.Debug(time.Now(), " 多元推送")

	// 使用 Notify 库发送
	if err := pusher.helper.Send(pusher.ctx, subject, html.EscapeString(body)); err != nil {
		log.Error("[Notify]", err)
	}

	// 飞书
	if pusher.conf.Lark.Enabled {
		sender.SendLark(pusher.conf.Lark.WebhookURL, subject, body, pusher.conf.Lark.MsgType == "card")
	}

	// Bark
	if pusher.conf.Bark.Enabled {
		sender.SendBark(pusher.conf.Bark.Server, subject, body)
	}

	// WebHook
	if pusher.conf.WebHook.Enabled {
		pusher.sendWebhook(subject, body, comment, pComment)
	}

	// WxPusher only needs the moderation state, never the rendered comment.
	if cfg := pusher.conf.WxPusher; cfg.Enabled {
		if err := sender.SendWxPusher(pusher.ctx, cfg.SPT, comment.IsPending); err != nil {
			log.Error("[WxPusher] ", err)
		}
	}
}

func (pusher *NotifyPusher) getAdminNotifySubjectBody(comment *entity.Comment, toUserID uint) (string, string) {
	// 评论内容文字截断
	// coContent := lib.TruncateString(comment.Content, 280)
	// if len([]rune(coContent)) > 280 {
	// 	coContent = coContent + "..."
	// }

	render := template.NewRenderer(pusher.dao, template.TYPE_NOTIFY, template.NewFileLoader(pusher.conf.NotifyTpl))
	notify := pusher.dao.FindCreateNotify(toUserID, comment.ID)

	var subject string
	if pusher.conf.NotifySubject != "" {
		subject = render.Render(&notify, pusher.conf.NotifySubject)
	}

	body := render.Render(&notify)
	if comment.IsPending {
		body = "[" + i18n.T("Pending") + "]\n\n" + body
	}

	return subject, body
}

func (pusher *NotifyPusher) sendWebhook(subject string, body string, comment *entity.Comment, pComment *entity.Comment) {
	var parentCommentDTO entity.CommentDTO
	if pComment != nil && !pComment.IsEmpty() {
		parentCommentDTO = pusher.dao.BuildCommentDTO(pComment)
	}

	sender.SendWebHook(pusher.conf.WebHook.URL, &sender.NotifyWebHookReqBody{
		NotifySubject: subject,
		NotifyBody:    body,
		Comment:       pusher.dao.BuildCommentDTO(comment),
		ParentComment: parentCommentDTO,
	})
}
