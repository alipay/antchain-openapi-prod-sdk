// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class LoginUcAuthRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 发送验证码返回的编号，≤64 字符
        [NameInMap("sms_verification_id")]
        [Validation(Required=true)]
        public string SmsVerificationId { get; set; }

        // 6 位数字短信验证码
        [NameInMap("code")]
        [Validation(Required=true)]
        public string Code { get; set; }

        // 用户同意条款版本，需与应用配置一致，≤128 字符
        [NameInMap("consent_version")]
        [Validation(Required=true)]
        public string ConsentVersion { get; set; }

        // 与发送验证码时传入的登录流程号一致，≤128 字符
        [NameInMap("login_flow")]
        [Validation(Required=true)]
        public string LoginFlow { get; set; }

    }

}
