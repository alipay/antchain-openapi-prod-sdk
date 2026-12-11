// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.MEDISAAS.Models
{
    public class QueryAntdigitalIntellidoctorHealthreportReportRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 用户ID
        [NameInMap("user_id")]
        [Validation(Required=true)]
        public string UserId { get; set; }

        // 客户侧租户 Code
        [NameInMap("custom_code")]
        [Validation(Required=true)]
        public string CustomCode { get; set; }

        // 报告日期，report_type为daily:20260824;weekly:202617;monthly:202608;yearly:2026
        [NameInMap("report_date")]
        [Validation(Required=true)]
        public string ReportDate { get; set; }

        // 报告类型,日/周/月/年报:daily / weekly / monthly / yearly
        [NameInMap("report_type")]
        [Validation(Required=true)]
        public string ReportType { get; set; }

        // 设备ID
        [NameInMap("device_id")]
        [Validation(Required=false)]
        public string DeviceId { get; set; }

    }

}
