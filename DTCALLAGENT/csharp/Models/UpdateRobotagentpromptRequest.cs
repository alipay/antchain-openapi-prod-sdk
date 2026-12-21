// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.DTCALLAGENT.Models
{
    public class UpdateRobotagentpromptRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        // 租户id
        [NameInMap("tenant_id")]
        [Validation(Required=true)]
        public string TenantId { get; set; }

        // 业务空间
        [NameInMap("instance_code")]
        [Validation(Required=true)]
        public string InstanceCode { get; set; }

        // agentid
        [NameInMap("robot_code")]
        [Validation(Required=true)]
        public string RobotCode { get; set; }

        // 提示词内容
        [NameInMap("sys_content_agent")]
        [Validation(Required=true)]
        public string SysContentAgent { get; set; }

        // 敏感词定义
        [NameInMap("sensitive_word_regex")]
        [Validation(Required=false)]
        public string SensitiveWordRegex { get; set; }

        // 敏感词回复
        [NameInMap("sensitive_word_reply")]
        [Validation(Required=false)]
        public string SensitiveWordReply { get; set; }

        // 开常白
        [NameInMap("opening_content")]
        [Validation(Required=false)]
        public string OpeningContent { get; set; }

        // 音色
        [NameInMap("voice_code")]
        [Validation(Required=false)]
        public string VoiceCode { get; set; }

        // 语速
        [NameInMap("speech_rate")]
        [Validation(Required=false)]
        public long? SpeechRate { get; set; }

    }

}
