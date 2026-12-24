package channels

import (
	"fmt"
	"message-nest/models"
	"message-nest/pkg/message"
	"message-nest/service/send_ins_service"
	"message-nest/service/send_way_service"
	"strings"
)

type DtalkRobotChannel struct{ *BaseChannel }

func NewDtalkRobotChannel() *DtalkRobotChannel {
	return &DtalkRobotChannel{BaseChannel: NewBaseChannel(MessageTypeDtalkRobot, []string{FormatTypeText, FormatTypeMarkdown})}
}

func (c *DtalkRobotChannel) SendUnified(msgObj interface{}, ins models.SendTasksIns, content *UnifiedMessageContent) (string, string) {
	auth, ok := msgObj.(*send_way_service.WayDetailDtalkRobot)
	if !ok {
		return "", "类型转换失败"
	}

	insService := send_ins_service.SendTaskInsService{}
	errStr, configInterface := insService.ValidateDiffIns(ins)
	if errStr != "" {
		return "", errStr
	}
	config, ok := configInterface.(models.InsDtalkRobotConfig)
	if !ok {
		return "", "钉钉应用机器人config校验失败"
	}

	contentType, formattedContent, err := c.FormatContent(content)
	if err != nil {
		return "", err.Error()
	}
	if strings.TrimSpace(formattedContent) == "" {
		return "", "钉钉应用机器人消息内容为空"
	}

	cli := message.DtalkRobot{
		WayID:        ins.WayID,
		ClientId:     auth.ClientId,
		ClientSecret: auth.ClientSecret,
		AgentId:      auth.AgentId,
		RobotCode:    auth.RobotCode,
		ApiHost:      auth.ApiHost,
		ProxyURL:     auth.ProxyURL,
	}

	var res []byte
	var errMsg string
	if contentType == FormatTypeText {
		res, err = cli.SendTextMessage(config.OpenConversationId, formattedContent)
		if err != nil {
			errMsg = fmt.Sprintf("发送失败：%s", err.Error())
		}
	} else if contentType == FormatTypeMarkdown {
		res, err = cli.SendMarkdownMessage(config.OpenConversationId, content.Title, formattedContent)
		if err != nil {
			errMsg = fmt.Sprintf("发送失败：%s", err.Error())
		}
	} else {
		errMsg = fmt.Sprintf("未知的钉钉应用机器人发送内容类型：%s", contentType)
	}

	return string(res), errMsg
}
