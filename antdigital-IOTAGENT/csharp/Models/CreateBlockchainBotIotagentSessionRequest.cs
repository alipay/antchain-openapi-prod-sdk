// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class CreateBlockchainBotIotagentSessionRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 智能体ID；设备模式可省略，由 client_id 权威绑定解析唯一 Agent；存量模式保留必传；显式传入须与解析结果一致（I-0152）
        [NameInMap("agent_id")]
        [Validation(Required=false)]
        public string AgentId { get; set; }

        // 用户ID；可省略；设备模式未传时由服务端分配会话级匿名身份并保存；后续从 Session 继承（I-0152）
        [NameInMap("user_id")]
        [Validation(Required=false)]
        public string UserId { get; set; }

        // 设备标识（如 MAC/IMEI）；设备模式主入口：按权威绑定解析 Agent/业务实例；存量模式为可选绑定校验（I-0152）
        [NameInMap("client_id")]
        [Validation(Required=false)]
        public string ClientId { get; set; }

        // 实例ID；设备绑定归属唯一时可省略，歧义时须补传；显式传入须与归属一致否则拒绝（I-0152）
        [NameInMap("instance_id")]
        [Validation(Required=false)]
        public string InstanceId { get; set; }

        // 客户端类型，可选；支持 DEFAULT_IOA_API（默认）、MOBILE_IOA_API（移动端 H5/App）、WEB_IOA_API（PC 网页端），不传默认走 DEFAULT_IOA_API
        [NameInMap("client_type")]
        [Validation(Required=false)]
        public string ClientType { get; set; }

    }

}
