// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.MEDISAAS.Models
{
    public class ImportAntdigitalIntellidoctorHealthInsightsRequest : TeaModel {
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

        // 设备 ID
        [NameInMap("deviceid")]
        [Validation(Required=false)]
        public string Deviceid { get; set; }

    }

}
