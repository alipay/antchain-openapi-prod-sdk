// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class PublishUcAuthRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 手机号，支持 +86 前缀或 11 位大陆手机号，≤16 字符
        [NameInMap("phone")]
        [Validation(Required=true)]
        public string Phone { get; set; }

        // 登录流程号，≤128 字符；同一流程内验证码才有效
        [NameInMap("login_flow")]
        [Validation(Required=true)]
        public string LoginFlow { get; set; }

    }

}
