// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.GESAAS_SPI.Models
{
    // 停车缴费订单状态信息
    public class ParkingOrderStatusInfo : TeaModel {
        // 订单编码
        /// <summary>
        /// <b>Example:</b>
        /// <para>1798234932684395</para>
        /// </summary>
        [NameInMap("order_no")]
        [Validation(Required=true)]
        public string OrderNo { get; set; }

        // 订单状态 0-待支付 1-支付中 2-已支付 3-作废 4-支付失败
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=true)]
        public long? Status { get; set; }

        // 车牌颜色
        /// <summary>
        /// <b>Example:</b>
        /// <para>01</para>
        /// </summary>
        [NameInMap("plate_color")]
        [Validation(Required=false)]
        public string PlateColor { get; set; }

        // 车牌号
        /// <summary>
        /// <b>Example:</b>
        /// <para>鲁B01C01</para>
        /// </summary>
        [NameInMap("plate_number")]
        [Validation(Required=false)]
        public string PlateNumber { get; set; }

        // 支付金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>23.89</para>
        /// </summary>
        [NameInMap("pay_amount")]
        [Validation(Required=true)]
        public string PayAmount { get; set; }

        // 支付时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2026-06-10 10:09:01</para>
        /// </summary>
        [NameInMap("pay_time")]
        [Validation(Required=false)]
        public string PayTime { get; set; }

    }

}
