package channels

import (
	"message-nest/pkg/message"
	"strings"
)

type DtalkRobotSDKChannel struct{ *BaseChannel }

func NewDtalkRobotSDKChannel() Channel {
	return &DtalkRobotSDKChannel{NewBaseChannel(ChannelDtalkRobot, []string{FormatTypeText, FormatTypeMarkdown})}
}

func (c *DtalkRobotSDKChannel) Send(config ChannelConfig, msg *Message) (*Result, error) {
	clientId := config.GetString("client_id")
	clientSecret := config.GetString("client_secret")
	robotCode := config.GetString("robot_code")
	openConversationId := config.GetString("open_conversation_id")
	if clientId == "" {
		return SendError("dtalk_robot config missing: client_id is required"), nil
	}
	if clientSecret == "" {
		return SendError("dtalk_robot config missing: client_secret is required"), nil
	}
	if robotCode == "" {
		return SendError("dtalk_robot config missing: robot_code is required"), nil
	}
	if strings.TrimSpace(openConversationId) == "" {
		return SendError("dtalk_robot config missing: open_conversation_id is required"), nil
	}

	contentType, formattedContent := c.FormatContent(msg)
	if strings.TrimSpace(formattedContent) == "" {
		return SendError("dtalk_robot message content is empty"), nil
	}

	cli := message.DtalkRobot{
		ClientId:     clientId,
		ClientSecret: clientSecret,
		AgentId:      config.GetString("agent_id"),
		RobotCode:    robotCode,
		ApiHost:      config.GetString("api_host"),
		ProxyURL:     config.GetString("proxy_url"),
	}

	var res []byte
	var err error
	if contentType == FormatTypeText {
		res, err = cli.SendTextMessage(openConversationId, formattedContent)
	} else if contentType == FormatTypeMarkdown {
		res, err = cli.SendMarkdownMessage(openConversationId, msg.Title, formattedContent)
	} else {
		return SendError("dtalk_robot message content is empty"), nil
	}

	if err != nil {
		return ErrorResult(string(res), err), nil
	}
	return SuccessResult(string(res)), nil
}
