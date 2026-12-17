// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 数字票根扩展字段
    public class StubExtraInfo : TeaModel {
        // 票面视觉
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://www.xx.com">https://www.xx.com</a></para>
        /// </summary>
        [NameInMap("ticket_vision")]
        [Validation(Required=false)]
        public string TicketVision { get; set; }

    }

}
