// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.MEDISAAS.Models
{
    public class ImportAntdigitalIntellidoctorHealthReportRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 租户Code
        [NameInMap("customcode")]
        [Validation(Required=true)]
        public string Customcode { get; set; }

        // 终端用户ID
        [NameInMap("userid")]
        [Validation(Required=true)]
        public string Userid { get; set; }

        // 物模型数据列表，JSON 数组字符串
        [NameInMap("datalist")]
        [Validation(Required=true)]
        public string Datalist { get; set; }

        // 用户设定的语言, 默认为zh-Hans即简体中文, 当前只支持zh-Hans和en
        [NameInMap("language")]
        [Validation(Required=false)]
        public string Language { get; set; }

        // 时区
        [NameInMap("timezone")]
        [Validation(Required=false)]
        public string Timezone { get; set; }

        // 所在地
        [NameInMap("location")]
        [Validation(Required=false)]
        public string Location { get; set; }

    }

}
