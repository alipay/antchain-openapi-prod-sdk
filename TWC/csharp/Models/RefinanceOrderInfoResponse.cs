// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 再融资订单信息
    public class RefinanceOrderInfoResponse : TeaModel {
        // 订单id
        /// <summary>
        /// <b>Example:</b>
        /// <para>20220118123123123</para>
        /// </summary>
        [NameInMap("order_id")]
        [Validation(Required=true)]
        public string OrderId { get; set; }

        // 合约id
        /// <summary>
        /// <b>Example:</b>
        /// <para>ABCDEFGH_IJKLMNO_dfadfadfafdadfadfsdffdadf</para>
        /// </summary>
        [NameInMap("application_id")]
        [Validation(Required=true)]
        public string ApplicationId { get; set; }

    }

}
